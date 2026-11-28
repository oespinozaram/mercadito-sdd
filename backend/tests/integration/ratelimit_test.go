package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"testing"

	"github.com/mercadito-biker/backend/internal/config"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Resp es una respuesta con encabezados, para las pruebas de límites (contracts/rate-limits.md).
type Resp struct {
	Code   int
	Header http.Header
	Body   map[string]any
}

func (r Resp) ErrCode() string { return ErrCode(r.Body) }

func (r Resp) RetryAfter() int {
	if e, ok := r.Body["error"].(map[string]any); ok {
		if v, ok := e["retryAfter"].(float64); ok {
			return int(v)
		}
	}
	return 0
}

// Send hace una petición a cualquier ruta (no solo /api/v1) y conserva los encabezados.
// csrf=false omite X-Requested-With para probar el rechazo anti-CSRF.
func (c *Client) Send(method, path string, body any, csrf bool) Resp {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.Base+path, rd)
	require.NoError(c.T, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if csrf {
		req.Header.Set("X-Requested-With", "mercadito")
	}
	if c.ForwardedFor != "" {
		req.Header.Set("X-Forwarded-For", c.ForwardedFor)
	}
	resp, err := c.HC.Do(req)
	require.NoError(c.T, err)
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return Resp{Code: resp.StatusCode, Header: resp.Header, Body: m}
}

// flushLimits borra los contadores rl:* (equivale a que venza la ventana).
func flushLimits(t *testing.T) {
	t.Helper()
	opt, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	rdb := redis.NewClient(opt)
	defer rdb.Close()
	ctx := context.Background()
	keys, err := rdb.Keys(ctx, "rl:*").Result()
	require.NoError(t, err)
	if len(keys) > 0 {
		require.NoError(t, rdb.Del(ctx, keys...).Err())
	}
}

// sensitiveLimits usa valores bajos para que la prueba sea rápida; los defectos se prueban en config.
var sensitiveLimits = config.RateLimits{
	UserPerMin: 10000, AnonPerMin: 10000,
	LoginPer15Min: 10, ForgotPerHour: 5, ResetEmailPerHour: 3, RegisterPerHour: 5,
}

func login(c *Client, email, pass string) Resp {
	return c.Send("POST", "/api/v1/auth/login", map[string]any{"email": email, "password": pass}, true)
}

// assertRateLimited comprueba la forma del 429 de un límite sensible (contracts/rate-limits.md).
func assertRateLimited(t *testing.T, r Resp) {
	t.Helper()
	require.Equal(t, 429, r.Code, "%v", r.Body)
	assert.Equal(t, "RATE_LIMITED", r.ErrCode())
	assert.Positive(t, r.RetryAfter())
	assert.Equal(t, strconv.Itoa(r.RetryAfter()), r.Header.Get("Retry-After"))
	// Los límites sensibles no publican su propio valor; si hay RateLimit-Limit, es el general.
	if l := r.Header.Get("RateLimit-Limit"); l != "" {
		assert.Equal(t, "10000", l)
	}
}

// generalLimits: 5 por minuto con sesión y 3 sin sesión; lo demás sin estorbar.
var generalLimits = config.RateLimits{
	UserPerMin: 5, AnonPerMin: 3,
	LoginPer15Min: 10000, ForgotPerHour: 10000, ResetEmailPerHour: 10000, RegisterPerHour: 10000,
}

func TestGeneralLimit(t *testing.T) {
	t.Run("encabezados y 429 sin sesión (FR-013, FR-015, FR-016)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits})
		anon := e.NewClient()

		r := anon.Send("GET", "/api/v1/zones", nil, true)
		require.Equal(t, 200, r.Code)
		assert.Equal(t, "3", r.Header.Get("RateLimit-Limit"))
		assert.Equal(t, "2", r.Header.Get("RateLimit-Remaining"))
		reset, err := strconv.Atoi(r.Header.Get("RateLimit-Reset"))
		require.NoError(t, err)
		assert.True(t, reset >= 1 && reset <= 60, "RateLimit-Reset=%d", reset)

		anon.Send("GET", "/api/v1/zones", nil, true)
		r = anon.Send("GET", "/api/v1/zones", nil, true)
		assert.Equal(t, "0", r.Header.Get("RateLimit-Remaining"))

		r = anon.Send("GET", "/api/v1/zones", nil, true)
		require.Equal(t, 429, r.Code)
		assert.Equal(t, "TOO_MANY_REQUESTS", r.ErrCode())
		assert.Positive(t, r.RetryAfter())
		assert.Equal(t, strconv.Itoa(r.RetryAfter()), r.Header.Get("Retry-After"))
	})

	t.Run("lo que no cuenta: salud, fotos y frontend (FR-019)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits})
		anon := e.NewClient()
		for i := 0; i < 5; i++ {
			for _, p := range []string{"/healthz", "/uploads/no-existe.jpg", "/", "/buscar"} {
				r := anon.Send("GET", p, nil, true)
				assert.Empty(t, r.Header.Get("RateLimit-Limit"), "%s no debe llevar encabezados", p)
			}
		}
		r := anon.Send("GET", "/api/v1/zones", nil, true)
		assert.Equal(t, 200, r.Code)
		assert.Equal(t, "2", r.Header.Get("RateLimit-Remaining"), "no se consumió el límite")
	})

	t.Run("rutas inexistentes y rechazos anti-CSRF también cuentan (FR-013)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits})
		anon := e.NewClient()

		r := anon.Send("GET", "/api/v1/no-existe", nil, true)
		assert.Equal(t, 404, r.Code)
		assert.Equal(t, "2", r.Header.Get("RateLimit-Remaining"))

		r = anon.Send("POST", "/api/v1/auth/login", map[string]any{}, false) // sin X-Requested-With
		assert.Equal(t, 403, r.Code)
		assert.Equal(t, "1", r.Header.Get("RateLimit-Remaining"))
	})

	t.Run("con sesión se cuenta por cuenta, no por dispositivo (Historia 3, esc. 3 y 4)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits})
		tepic := e.CreateZone("Tepic")
		ana := e.CreateRider("Ana", tepic) // el registro no cuenta para Ana: aún no tenía sesión
		beto := e.CreateRider("Beto", tepic)

		// Segundo dispositivo de Ana: misma sesión, otro cliente.
		ana2 := e.NewClient()
		u, _ := url.Parse(ana.Base)
		ana2.HC.Jar.SetCookies(u, ana.HC.Jar.Cookies(u))

		r := ana.Send("GET", "/api/v1/auth/me", nil, true)
		require.Equal(t, 200, r.Code)
		assert.Equal(t, "5", r.Header.Get("RateLimit-Limit"))
		for i := 0; i < 2; i++ {
			ana.Send("GET", "/api/v1/auth/me", nil, true)
			ana2.Send("GET", "/api/v1/auth/me", nil, true)
		}
		r = ana2.Send("GET", "/api/v1/auth/me", nil, true) // 6ª entre los dos dispositivos
		assert.Equal(t, 429, r.Code)
		assert.Equal(t, "TOO_MANY_REQUESTS", r.ErrCode())

		r = beto.Send("GET", "/api/v1/auth/me", nil, true)
		assert.Equal(t, 200, r.Code, "otro usuario no se ve afectado (SC-006)")
	})

	t.Run("abrir el chat en tiempo real cuenta (edge case del chat)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits})
		anon := e.NewClient()
		for i := 0; i < 3; i++ {
			anon.Send("GET", "/api/v1/zones", nil, true)
		}
		r := anon.Send("GET", "/ws", nil, true)
		assert.Equal(t, 429, r.Code)
	})

	t.Run("sin Redis se deja pasar y no hay encabezados (research §9)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: generalLimits}, WithoutRedis())
		anon := e.NewClient()
		for i := 0; i < 20; i++ {
			r := anon.Send("GET", "/api/v1/zones", nil, true)
			require.Equal(t, 200, r.Code)
			assert.Empty(t, r.Header.Get("RateLimit-Limit"))
		}
	})
}

func TestSensitiveLimits(t *testing.T) {
	t.Run("login: por IP + correo normalizado, sin bloquear a otros (FR-010)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: sensitiveLimits})
		tepic := e.CreateZone("Tepic")
		e.CreateRider("Ana", tepic)
		e.CreateRider("Beto", tepic)
		anon := e.NewClient()

		var last Resp
		for i := 0; i < 11; i++ {
			email := "ana@test.mx"
			if i%2 == 1 {
				email = " Ana@Test.MX " // cuenta junto con el anterior
			}
			last = login(anon, email, "incorrecta")
		}
		assertRateLimited(t, last)

		// Otra persona en la misma red entra con su propio correo.
		assert.Equal(t, 200, login(e.NewClient(), "beto@test.mx", "clave-segura-1").Code)

		// Al vencer la ventana, Ana vuelve a poder entrar.
		flushLimits(t)
		assert.Equal(t, 200, login(e.NewClient(), "ana@test.mx", "clave-segura-1").Code)
	})

	t.Run("restablecer: por red con aviso y por correo en silencio (FR-011, FR-020)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: sensitiveLimits, TrustedProxies: []string{"127.0.0.1"}})
		e.CreateRider("Caro", e.CreateZone("Tepic"))
		a := e.NewClient()
		a.ForwardedFor = "203.0.113.10"
		forgot := func(c *Client) Resp {
			return c.Send("POST", "/api/v1/auth/password/forgot", map[string]any{"email": "caro@test.mx"}, true)
		}
		for i := 0; i < 5; i++ {
			assert.Equal(t, 202, forgot(a).Code, "solicitud %d", i+1)
		}
		assertRateLimited(t, forgot(a)) // 6ª desde la misma red
		assert.LessOrEqual(t, e.Mail.Count(), 3, "como máximo 3 correos por hora a la misma dirección")

		// Desde otra red: la respuesta es la de siempre, pero no sale un correo más.
		b := e.NewClient()
		b.ForwardedFor = "198.51.100.20"
		assert.Equal(t, 202, forgot(b).Code)
		assert.Equal(t, 3, e.Mail.Count())
	})

	t.Run("registro: contador compartido entre ciclista y tienda (FR-012)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: sensitiveLimits})
		tepic := e.CreateZone("Tepic")
		for _, n := range []string{"Uno", "Dos", "Tres", "Cuatro", "Cinco"} {
			e.CreateRider(n, tepic)
		}
		anon := e.NewClient()
		r := anon.Send("POST", "/api/v1/auth/register/rider", map[string]any{
			"email": "seis@test.mx", "password": "clave-segura-1", "displayName": "Seis",
			"label": "ciclista", "phone": "3111234567", "zoneId": tepic,
		}, true)
		assertRateLimited(t, r)

		code, m := anon.Multipart("POST", "/auth/register/shop", map[string]string{
			"email": "tienda@test.mx", "password": "clave-segura-1", "businessName": "Bici Nayarit",
			"address": "Centro", "phone": "3111234567", "zoneId": strconv.Itoa(tepic),
		}, nil)
		assert.Equal(t, 429, code)
		assert.Equal(t, "RATE_LIMITED", ErrCode(m))
	})

	t.Run("IP falsificada: sin proxies de confianza, X-Forwarded-For no cuenta (FR-018)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: sensitiveLimits})
		e.CreateRider("Ana", e.CreateZone("Tepic"))
		anon := e.NewClient()
		var last Resp
		for i := 0; i < 11; i++ {
			anon.ForwardedFor = "203.0.113." + strconv.Itoa(i+1) // inventa una IP en cada intento
			last = login(anon, "ana@test.mx", "incorrecta")
		}
		assertRateLimited(t, last)
	})

	t.Run("IP de confianza: cada visitante real tiene su contador (FR-018)", func(t *testing.T) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: sensitiveLimits, TrustedProxies: []string{"127.0.0.1"}})
		e.CreateRider("Ana", e.CreateZone("Tepic"))
		a := e.NewClient()
		a.ForwardedFor = "203.0.113.10"
		for i := 0; i < 10; i++ {
			login(a, "ana@test.mx", "incorrecta")
		}
		assertRateLimited(t, login(a, "ana@test.mx", "incorrecta"))

		b := e.NewClient()
		b.ForwardedFor = "198.51.100.20"
		assert.Equal(t, 401, login(b, "ana@test.mx", "incorrecta").Code, "otra red no comparte el límite")
	})
}
