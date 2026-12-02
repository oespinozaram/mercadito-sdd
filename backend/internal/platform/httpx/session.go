package httpx

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"gorm.io/gorm"
)

const (
	CookieName   = "mb_session"
	SessionTTL   = 30 * 24 * time.Hour
	csrfHeader   = "X-Requested-With"
	csrfValue    = "mercadito"
	principalKey = "principal"
)

// Principal es la identidad de quien hace la petición (sin datos privados innecesarios).
type Principal struct {
	ID           uuid.UUID
	Role         string // rider | shop | admin
	Status       string // active | pending_review | rejected | suspended
	UnlockStatus string
	ZoneID       int
	// EmailVerified da el uso completo de la app; siempre es verdadero para administradores
	// (spec 003, FR-013 a FR-017).
	EmailVerified bool
}

func (p *Principal) IsUnlocked() bool {
	return p.UnlockStatus == "endorsements" || p.UnlockStatus == "admin"
}

// Sessions administra las sesiones del lado del servidor (solo se guarda el hash del token).
type Sessions struct {
	DB     *gorm.DB
	Clock  clock.Clock
	Secure bool
}

func hashToken(t string) []byte {
	h := sha256.Sum256([]byte(t))
	return h[:]
}

func NewToken() (token string, hash []byte, err error) {
	b := make([]byte, 32)
	if _, err = rand.Read(b); err != nil {
		return
	}
	token = base64.RawURLEncoding.EncodeToString(b)
	return token, hashToken(token), nil
}

func HashToken(t string) []byte { return hashToken(t) }

// Start crea la sesión y escribe la cookie.
func (s *Sessions) Start(c *gin.Context, userID uuid.UUID) error {
	token, hash, err := NewToken()
	if err != nil {
		return err
	}
	exp := s.Clock.Now().Add(SessionTTL)
	if err := s.DB.Exec(`INSERT INTO sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)`, userID, hash, exp).Error; err != nil {
		return err
	}
	s.setCookie(c, token, int(SessionTTL.Seconds()))
	return nil
}

func (s *Sessions) setCookie(c *gin.Context, value string, maxAge int) {
	c.SetSameSite(2) // Lax
	c.SetCookie(CookieName, value, maxAge, "/", "", s.Secure, true)
}

// End borra la sesión actual y la cookie.
func (s *Sessions) End(c *gin.Context) {
	if tok, err := c.Cookie(CookieName); err == nil {
		s.DB.Exec(`DELETE FROM sessions WHERE token_hash = ?`, hashToken(tok))
	}
	s.setCookie(c, "", -1)
}

// DeleteAllFor invalida todas las sesiones de un usuario (suspensión, cambio de contraseña).
func (s *Sessions) DeleteAllFor(userID uuid.UUID) error {
	return s.DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID).Error
}

type principalRow struct {
	ID            uuid.UUID
	Role          string
	Status        string
	UnlockStatus  string
	ZoneID        *int
	SessionID     uuid.UUID
	ExpiresAt     time.Time
	EmailVerified bool
}

// Lookup resuelve el principal a partir de la cookie; devuelve nil si no hay sesión válida.
func (s *Sessions) Lookup(c *gin.Context) *Principal {
	tok, err := c.Cookie(CookieName)
	if err != nil || tok == "" {
		return nil
	}
	now := s.Clock.Now()
	var r principalRow
	res := s.DB.Raw(`SELECT u.id, u.role::text AS role, u.status::text AS status, u.unlock_status::text AS unlock_status,
		u.zone_id, s.id AS session_id, s.expires_at,
		(u.role = 'admin' OR u.email_verified_at IS NOT NULL) AS email_verified
		FROM sessions s JOIN users u ON u.id = s.user_id
		WHERE s.token_hash = ? AND s.expires_at > ?`, hashToken(tok), now).Scan(&r)
	if res.Error != nil || res.RowsAffected == 0 || r.Status == "suspended" {
		return nil
	}
	// Renovación deslizante, como mucho una vez por hora.
	if r.ExpiresAt.Before(now.Add(SessionTTL - time.Hour)) {
		s.DB.Exec(`UPDATE sessions SET expires_at = ?, updated_at = now() WHERE id = ?`, now.Add(SessionTTL), r.SessionID)
	}
	p := &Principal{ID: r.ID, Role: r.Role, Status: r.Status, UnlockStatus: r.UnlockStatus, EmailVerified: r.EmailVerified}
	if r.ZoneID != nil {
		p.ZoneID = *r.ZoneID
	}
	return p
}

// LoadSession carga el principal (si existe) sin exigirlo.
func (s *Sessions) LoadSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		if p := s.Lookup(c); p != nil {
			c.Set(principalKey, p)
		}
		c.Next()
	}
}

// Current devuelve el principal de la petición o nil.
func Current(c *gin.Context) *Principal {
	if v, ok := c.Get(principalKey); ok {
		return v.(*Principal)
	}
	return nil
}

func RequireSession() gin.HandlerFunc {
	return func(c *gin.Context) {
		if Current(c) == nil {
			Fail(c, Err("AUTH_REQUIRED"))
			return
		}
		c.Next()
	}
}

// RequireVerified bloquea a quien tiene sesión con el correo sin verificar (spec 003, FR-014). Sin
// sesión deja pasar: donde hace falta sesión, RequireSession va antes; en las rutas públicas de
// perfil, el visitante sigue entrando.
func RequireVerified() gin.HandlerFunc {
	return func(c *gin.Context) {
		if p := Current(c); p != nil && !p.EmailVerified {
			Fail(c, Err("EMAIL_NOT_VERIFIED"))
			return
		}
		c.Next()
	}
}

func RequireAdmin() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Current(c)
		if p == nil {
			Fail(c, Err("AUTH_REQUIRED"))
			return
		}
		if p.Role != "admin" {
			Fail(c, Err("ADMIN_ONLY"))
			return
		}
		c.Next()
	}
}

// RequireRider exige una cuenta de ciclista/mecánico.
func RequireRider() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Current(c)
		if p == nil {
			Fail(c, Err("AUTH_REQUIRED"))
			return
		}
		if p.Role != "rider" {
			Fail(c, Err("FORBIDDEN"))
			return
		}
		c.Next()
	}
}

// RequireApprovedIfShop bloquea a las tiendas que aún no están aprobadas.
func RequireApprovedIfShop() gin.HandlerFunc {
	return func(c *gin.Context) {
		p := Current(c)
		if p != nil && p.Role == "shop" && p.Status != "active" {
			Fail(c, Err("SHOP_PENDING_REVIEW"))
			return
		}
		c.Next()
	}
}

// RequireCSRFHeader protege las peticiones que modifican datos.
func RequireCSRFHeader() gin.HandlerFunc {
	return func(c *gin.Context) {
		switch c.Request.Method {
		case "GET", "HEAD", "OPTIONS":
			c.Next()
			return
		}
		if c.GetHeader(csrfHeader) != csrfValue {
			Fail(c, Err("FORBIDDEN"))
			return
		}
		c.Next()
	}
}
