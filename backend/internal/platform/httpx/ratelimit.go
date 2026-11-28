package httpx

import (
	"log/slog"
	"math"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/cache"
)

// retrySeconds redondea hacia arriba el tiempo de espera, con un mínimo de 1 s.
func retrySeconds(d time.Duration) int {
	s := int(math.Ceil(d.Seconds()))
	if s < 1 {
		return 1
	}
	return s
}

// Limit cuenta una petición sobre key y, si se superó el límite, responde 429 RATE_LIMITED con
// el tiempo de espera y devuelve false. Sin Redis deja pasar. Los límites sensibles no publican
// encabezados RateLimit-* (contracts/rate-limits.md).
func Limit(c *gin.Context, ca *cache.Cache, key string, limit int, window time.Duration) bool {
	r := ca.Count(c.Request.Context(), key, window)
	if r.OK && r.Count > int64(limit) {
		Fail(c, RetryErr("RATE_LIMITED", retrySeconds(r.ResetIn)))
		return false
	}
	return true
}

// ForPaths aplica el middleware h solo si la ruta coincide; si no, sigue de largo. h es un
// middleware normal (llama a c.Next() o aborta). Montado con r.Use, también corre en NoRoute, así
// que cubre rutas que no existen (FR-013). Para encadenar varios, se monta un ForPaths por cada uno.
func ForPaths(match func(path string) bool, h gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		if match(c.Request.URL.Path) {
			h(c)
			return
		}
		c.Next()
	}
}

// lastRedisWarn guarda cuándo se avisó por última vez que Redis no responde (FR-022).
var lastRedisWarn atomic.Int64

func warnRedisDown() {
	now := time.Now().Unix()
	last := lastRedisWarn.Load()
	if now-last >= 60 && lastRedisWarn.CompareAndSwap(last, now) {
		slog.Warn("límite de peticiones desactivado: Redis no disponible")
	}
}

// RateLimitGeneral es el límite general (FR-013): por cuenta con sesión (rl:api:u:{ID}) o por IP
// real sin sesión (rl:api:ip:{ip}), ventana de 1 minuto (data-model.md Contador.Clave). Publica
// RateLimit-* en cada respuesta (FR-016) y responde 429 TOO_MANY_REQUESTS al superarlo (FR-015).
// Debe montarse después de LoadSession y antes del control anti-CSRF.
func RateLimitGeneral(ca *cache.Cache, userPerMin, anonPerMin int) gin.HandlerFunc {
	return func(c *gin.Context) {
		key, limit := "rl:api:ip:"+c.ClientIP(), anonPerMin
		if p := Current(c); p != nil {
			key, limit = "rl:api:u:"+p.ID.String(), userPerMin
		}
		r := ca.Count(c.Request.Context(), key, time.Minute)
		if !r.OK {
			warnRedisDown()
			c.Next()
			return
		}
		reset := retrySeconds(r.ResetIn)
		remaining := int64(limit) - r.Count
		if remaining < 0 {
			remaining = 0
		}
		h := c.Writer.Header()
		h.Set("RateLimit-Limit", strconv.Itoa(limit))
		h.Set("RateLimit-Remaining", strconv.FormatInt(remaining, 10))
		h.Set("RateLimit-Reset", strconv.Itoa(reset))
		if r.Count > int64(limit) {
			Fail(c, RetryErr("TOO_MANY_REQUESTS", reset))
			return
		}
		c.Next()
	}
}

// RateLimitIP limita intentos por IP real (clave `rl:{name}:{ip}`, data-model.md Contador.Clave).
func RateLimitIP(ca *cache.Cache, name string, limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !Limit(c, ca, "rl:"+name+":"+c.ClientIP(), limit, window) {
			return
		}
		c.Next()
	}
}
