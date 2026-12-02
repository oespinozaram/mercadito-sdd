package auth

import (
	"github.com/google/uuid"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/users"
)

type Handler struct {
	Svc      *Service
	Users    *users.Service
	Sessions *httpx.Sessions
	Cache    *cache.Cache
	Limits   config.RateLimits
	Verify   config.VerifyLimits
}

// Register monta las rutas. account exige sesión, pero no correo verificado.
func (h *Handler) Register(public, account *gin.RouterGroup) {
	// Registro: un solo contador por IP para ciclista y tienda (rl:register:{ip}, FR-012).
	register := httpx.RateLimitIP(h.Cache, "register", h.Limits.RegisterPerHour, time.Hour)
	public.POST("/auth/register/rider", register, h.registerRider)
	public.POST("/auth/register/shop", register, h.registerShop)
	public.POST("/auth/login", h.login) // límite por IP + correo dentro del handler (FR-010)
	public.POST("/auth/password/forgot", httpx.RateLimitIP(h.Cache, "forgot", h.Limits.ForgotPerHour, time.Hour), h.forgot)
	public.POST("/auth/password/reset", h.reset)
	public.POST("/auth/verification/confirm", h.confirmEmail)
	account.POST("/auth/verification/resend", h.resendVerification)
	account.POST("/auth/logout", h.logout)
	account.GET("/auth/me", h.me)
}

func (h *Handler) respondMe(c *gin.Context, code int, id uuid.UUID) {
	m, err := h.Users.Me(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(code, m)
}

func (h *Handler) registerRider(c *gin.Context) {
	var in RiderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	id, err := h.Svc.RegisterRider(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Sessions.Start(c, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.respondMe(c, http.StatusCreated, id)
}

func (h *Handler) registerShop(c *gin.Context) {
	in := ShopInput{
		Email: c.PostForm("email"), Password: c.PostForm("password"), PasswordConfirm: c.PostForm("passwordConfirm"), BusinessName: c.PostForm("businessName"),
		Address: c.PostForm("address"), Phone: c.PostForm("phone"),
	}
	z, err := strconv.Atoi(c.PostForm("zoneId"))
	if err != nil {
		httpx.Fail(c, httpx.Err("ZONE_UNAVAILABLE"))
		return
	}
	in.ZoneID = z
	if fh, err := c.FormFile("logo"); err == nil {
		f, err := fh.Open()
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		defer f.Close()
		in.Logo = f
	}
	id, err := h.Svc.RegisterShop(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Sessions.Start(c, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.respondMe(c, http.StatusCreated, id)
}

func (h *Handler) login(c *gin.Context) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	// rl:login:{ip}:{correo} (data-model.md Contador.Clave): cada persona de una misma red tiene
	// su propio límite, y cada cuenta queda protegida contra intentos repetidos.
	key := "rl:login:" + c.ClientIP() + ":" + normalizeEmail(in.Email)
	if !httpx.Limit(c, h.Cache, key, h.Limits.LoginPer15Min, 15*time.Minute) {
		return
	}
	id, err := h.Svc.Login(c.Request.Context(), in.Email, in.Password)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if err := h.Sessions.Start(c, id); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.respondMe(c, http.StatusOK, id)
}

func (h *Handler) logout(c *gin.Context) {
	h.Sessions.End(c)
	httpx.NoContent(c)
}

func (h *Handler) me(c *gin.Context) {
	p := httpx.Current(c)
	h.respondMe(c, http.StatusOK, p.ID)
}

func (h *Handler) forgot(c *gin.Context) {
	var in struct {
		Email string `json:"email"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.ForgotPassword(c.Request.Context(), in.Email); err != nil {
		c.Error(err) //nolint:errcheck // se registra, pero la respuesta no revela nada
	}
	c.Status(http.StatusAccepted)
}

// confirmEmail no pide sesión: basta el enlace y el botón (spec 003, FR-008).
func (h *Handler) confirmEmail(c *gin.Context) {
	var in struct {
		Token string `json:"token"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	already, err := h.Svc.ConfirmEmail(c.Request.Context(), in.Token)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"alreadyVerified": already})
}

// resendVerification evalúa los límites de lo particular a lo general: así una persona insistente no
// gasta el de su red, ni una red el de toda la app (spec 003, research.md §7).
func (h *Handler) resendVerification(c *gin.Context) {
	p := httpx.Current(c)
	if p.EmailVerified {
		httpx.NoContent(c)
		return
	}
	if !httpx.Limit(c, h.Cache, "rl:verify:"+p.ID.String(), h.Verify.EmailPerHour, time.Hour) ||
		!httpx.Limit(c, h.Cache, "rl:verify-ip:"+c.ClientIP(), h.Verify.IPPerHour, time.Hour) {
		return
	}
	if !httpx.Limit(c, h.Cache, verifyDayKey, h.Verify.EmailsPerDay, verifyDayWindow) {
		warnVerifyDayReached()
		return
	}
	if err := h.Svc.ResendVerification(c.Request.Context(), p.ID); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) reset(c *gin.Context) {
	var in struct {
		Token       string `json:"token"`
		NewPassword string `json:"newPassword"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.ResetPassword(c.Request.Context(), in.Token, in.NewPassword); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
