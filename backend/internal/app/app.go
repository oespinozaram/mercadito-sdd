// Package app ensambla el router con todas sus dependencias; lo usan main y las pruebas de integración.
package app

import (
	"log/slog"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/mail"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/settings"
	"github.com/mercadito-biker/backend/internal/web"
	"github.com/mercadito-biker/backend/internal/zones"
	"gorm.io/gorm"
)

type Deps struct {
	Config config.Config
	DB     *gorm.DB
	Cache  *cache.Cache
	Clock  clock.Clock
	Mailer mail.Sender
	Store  *storage.Store
	Hub    *realtime.Hub
}

// New construye el router completo.
func New(d Deps) *gin.Engine {
	if d.Config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	// IP real (FR-018): solo se acepta X-Forwarded-For de los proxies configurados. Sin lista,
	// no se confía en nadie y la IP es la del socket. config.Load ya validó el formato.
	if err := r.SetTrustedProxies(d.Config.TrustedProxies); err != nil {
		panic(err)
	}
	limits := d.Config.RateLimits.WithDefaults()
	r.Use(gin.Recovery(), requestLog(), web.SecurityHeaders())
	// Límite de cuerpo: 50 MB en multipart (fotos); el JSON se acota por handler.
	r.MaxMultipartMemory = 8 << 20
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 50<<20)
		c.Next()
	})

	sessions := &httpx.Sessions{DB: d.DB, Clock: d.Clock, Secure: d.Config.SessionSecure}

	// Límite general (FR-013): a nivel del motor para que también cuente las rutas /api/* que no
	// existen (NoRoute) y, al ir antes del control anti-CSRF, también los rechazos 403. Cubre
	// GET /ws sin tocar su ruta: chat.ServeWS sigue buscando la sesión por su cuenta.
	r.Use(
		httpx.ForPaths(isAPIorWS, sessions.LoadSession()),
		httpx.ForPaths(isAPIorWS, httpx.RateLimitGeneral(d.Cache, limits.UserPerMin, limits.AnonPerMin)),
	)

	api := r.Group("/api/v1", httpx.RequireCSRFHeader())
	// account: lo único que conserva una cuenta sin verificar dentro de la app (spec 003, FR-014).
	account := api.Group("", httpx.RequireSession())
	// session: exige además el correo verificado; toda ruta con sesión queda protegida por defecto.
	session := api.Group("", httpx.RequireSession(), httpx.RequireVerified())
	admin := api.Group("/admin", httpx.RequireAdmin())

	settingsSvc := &settings.Service{DB: d.DB, Cache: d.Cache}
	(&settings.Handler{Svc: settingsSvc}).Register(session, admin)

	zonesSvc := &zones.Service{DB: d.DB, Cache: d.Cache}
	(&zones.Handler{Svc: zonesSvc}).Register(api, admin)

	registerStories(d, limits, sessions, zonesSvc, settingsSvc, api, account, session, admin, r)

	web.Register(r, d.DB, d.Cache, d.Store.Dir)
	return r
}

// isAPIorWS dice qué cuenta para el límite general: la API y la conexión del chat. No cuentan
// /healthz, /uploads ni el frontend (FR-019).
func isAPIorWS(p string) bool { return strings.HasPrefix(p, "/api/") || p == "/ws" }

// requestLog registra método, ruta y estado; nunca cuerpos ni datos personales.
func requestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		slog.Info("http", "method", c.Request.Method, "path", c.FullPath(), "status", c.Writer.Status())
		for _, e := range c.Errors { // errores internos (500): solo el mensaje técnico, nunca cuerpos ni datos personales
			slog.Error("error interno", "path", c.FullPath(), "error", e.Err)
		}
	}
}
