// Package integration prueba cada historia contra PostgreSQL y Redis reales (testcontainers).
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/app"
	"github.com/mercadito-biker/backend/internal/auth"
	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/db"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpg "github.com/testcontainers/testcontainers-go/modules/postgres"
	tcredis "github.com/testcontainers/testcontainers-go/modules/redis"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var (
	pgDSN    string
	redisURL string
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	pg, err := tcpg.Run(ctx, "postgres:18",
		tcpg.WithDatabase("mb"), tcpg.WithUsername("mb"), tcpg.WithPassword("mb"),
		tcpg.BasicWaitStrategies())
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo iniciar PostgreSQL (¿Docker está corriendo?):", err)
		os.Exit(1)
	}
	rd, err := tcredis.Run(ctx, "redis:8")
	if err != nil {
		fmt.Fprintln(os.Stderr, "no se pudo iniciar Redis:", err)
		os.Exit(1)
	}
	pgDSN, _ = pg.ConnectionString(ctx, "sslmode=disable")
	redisURL, _ = rd.ConnectionString(ctx)

	auth.BcryptCost = 4
	code := m.Run()
	_ = testcontainers.TerminateContainer(pg)
	_ = testcontainers.TerminateContainer(rd)
	os.Exit(code)
}

type sentMail struct{ To, Subject, Body string }

// verifySubject es el asunto del correo de verificación (spec 003). CaptureMail lo guarda aparte
// para que las pruebas anteriores sigan contando solo los correos que conocían.
const verifySubject = "Verifica tu correo de Mercadito Biker"

// CaptureMail guarda los correos enviados para poder leer los enlaces.
type CaptureMail struct {
	mu            sync.Mutex
	Sent          []struct{ To, Subject, Body string }
	Verifications []sentMail
	Fail          bool // simula que el envío falla
}

func (m *CaptureMail) Send(_ context.Context, to, subject, body string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.Fail {
		return errors.New("535 envío rechazado (simulado)")
	}
	if subject == verifySubject {
		m.Verifications = append(m.Verifications, sentMail{to, subject, body})
		return nil
	}
	m.Sent = append(m.Sent, struct{ To, Subject, Body string }{to, subject, body})
	return nil
}

func (m *CaptureMail) Count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.Sent)
}

var tokenRe = regexp.MustCompile(`token=([A-Za-z0-9_-]+)`)

func (m *CaptureMail) LastToken(t *testing.T) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	require.NotEmpty(t, m.Sent, "no se envió ningún correo")
	mm := tokenRe.FindStringSubmatch(m.Sent[len(m.Sent)-1].Body)
	require.Len(t, mm, 2, "el correo no trae token")
	return mm[1]
}

// VerificationCount cuenta los correos de verificación enviados.
func (m *CaptureMail) VerificationCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.Verifications)
}

// LastVerification devuelve el último correo de verificación y el token de su enlace.
func (m *CaptureMail) LastVerification(t *testing.T) (sentMail, string) {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	require.NotEmpty(t, m.Verifications, "no se envió ningún correo de verificación")
	last := m.Verifications[len(m.Verifications)-1]
	mm := tokenRe.FindStringSubmatch(last.Body)
	require.Len(t, mm, 2, "el correo no trae token")
	return last, mm[1]
}

func (m *CaptureMail) LastVerificationToken(t *testing.T) string {
	t.Helper()
	_, token := m.LastVerification(t)
	return token
}

// Env es un entorno limpio por prueba.
type Env struct {
	T      *testing.T
	DB     *gorm.DB
	Cache  *cache.Cache
	Clock  *clock.Fake
	Mail   *CaptureMail
	Hub    *realtime.Hub
	Server *httptest.Server
}

// EnvOption ajusta cómo se arma el entorno de prueba.
type EnvOption func(*envOptions)

type envOptions struct {
	withoutRedis bool
	uploads      string
}

// WithUploads guarda las fotos en una carpeta conocida.
func WithUploads(dir string) EnvOption { return func(o *envOptions) { o.uploads = dir } }

// WithoutRedis arma el entorno con la caché deshabilitada (Redis caído: los límites dejan pasar).
func WithoutRedis() EnvOption { return func(o *envOptions) { o.withoutRedis = true } }

// HighLimits no estorba a las pruebas de la spec 001, que registran muchas cuentas desde la misma
// IP. El login se deja en su valor real (10) para que su prueba lo siga validando (FR-021).
var HighLimits = config.RateLimits{
	UserPerMin: 10000, AnonPerMin: 10000, LoginPer15Min: 10,
	ForgotPerHour: 10000, ResetEmailPerHour: 10000, RegisterPerHour: 10000,
}

func NewEnv(t *testing.T) *Env {
	t.Helper()
	return NewEnvWithConfig(t, config.Config{RateLimits: HighLimits})
}

// NewEnvWithConfig permite probar con límites bajos, TrustedProxies o sin Redis.
func NewEnvWithConfig(t *testing.T, cfg config.Config, opts ...EnvOption) *Env {
	t.Helper()
	var o envOptions
	for _, opt := range opts {
		opt(&o)
	}
	if cfg.AppURL == "" {
		cfg.AppURL = "http://localhost:8080"
	}
	g, err := db.Open(pgDSN)
	require.NoError(t, err)
	require.NoError(t, db.Migrate(g))
	require.NoError(t, g.Exec(`TRUNCATE users, zones RESTART IDENTITY CASCADE`).Error)
	require.NoError(t, g.Exec(`UPDATE settings SET min_endorsements=3, listing_promo_price_cents=9900,
		shop_promo_monthly_price_cents=29900 WHERE id=1`).Error)

	opt, err := redis.ParseURL(redisURL)
	require.NoError(t, err)
	require.NoError(t, redis.NewClient(opt).FlushAll(context.Background()).Err())
	cacheURL := redisURL
	if o.withoutRedis {
		cacheURL = ""
	}
	ca, err := cache.New(cacheURL)
	require.NoError(t, err)

	uploads := o.uploads
	if uploads == "" {
		uploads = t.TempDir()
	}
	store, err := storage.New(uploads)
	require.NoError(t, err)
	e := &Env{T: t, DB: g, Cache: ca, Clock: clock.NewFake(time.Date(2026, 11, 26, 12, 0, 0, 0, time.UTC)),
		Mail: &CaptureMail{}, Hub: realtime.NewHub()}
	router := app.New(app.Deps{
		Config: cfg, DB: g, Cache: ca, Clock: e.Clock,
		Mailer: e.Mail, Store: store, Hub: e.Hub,
	})
	e.Server = httptest.NewServer(router)
	t.Cleanup(func() {
		e.Server.Close()
		if sqlDB, err := g.DB(); err == nil {
			sqlDB.Close()
		}
	})
	return e
}

// Client es un navegador simulado con su propia cookie de sesión.
type Client struct {
	T            *testing.T
	Base         string
	HC           *http.Client
	ID           uuid.UUID // se llena en los fixtures
	ForwardedFor string    // si no está vacío, se envía como X-Forwarded-For (pruebas de IP real)
}

func (e *Env) NewClient() *Client {
	jar, _ := cookiejar.New(nil)
	return &Client{T: e.T, Base: e.Server.URL, HC: &http.Client{Jar: jar}}
}

func (c *Client) do(req *http.Request) (int, []byte) {
	req.Header.Set("X-Requested-With", "mercadito")
	if c.ForwardedFor != "" {
		req.Header.Set("X-Forwarded-For", c.ForwardedFor)
	}
	resp, err := c.HC.Do(req)
	require.NoError(c.T, err)
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b
}

// JSON envía y recibe JSON. La respuesta se decodifica a un mapa (vacío si no hay cuerpo).
func (c *Client) JSON(method, path string, body any) (int, map[string]any) {
	// Las pruebas anteriores a la spec 003 registran sin confirmar la contraseña.
	if m, ok := body.(map[string]any); ok && strings.HasPrefix(path, "/auth/register/") {
		if _, has := m["passwordConfirm"]; !has {
			m = maps.Clone(m)
			m["passwordConfirm"] = m["password"]
			body = m
		}
	}
	code, raw := c.Raw(method, path, body)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return code, m
}

func (c *Client) Raw(method, path string, body any) (int, []byte) {
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, c.Base+"/api/v1"+path, rd)
	require.NoError(c.T, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return c.do(req)
}

// List recibe una respuesta cuyo cuerpo es un arreglo JSON.
func (c *Client) List(path string) (int, []map[string]any) {
	code, raw := c.Raw("GET", path, nil)
	var out []map[string]any
	_ = json.Unmarshal(raw, &out)
	return code, out
}

// Multipart envía campos de texto y archivos (campo → lista de contenidos).
func (c *Client) Multipart(method, path string, fields map[string]string, files map[string][][]byte) (int, map[string]any) {
	if _, has := fields["passwordConfirm"]; !has && strings.HasPrefix(path, "/auth/register/") {
		fields = maps.Clone(fields)
		fields["passwordConfirm"] = fields["password"]
	}
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(c.T, w.WriteField(k, v))
	}
	for k, list := range files {
		for i, content := range list {
			fw, err := w.CreateFormFile(k, fmt.Sprintf("%s%d.jpg", k, i))
			require.NoError(c.T, err)
			_, _ = fw.Write(content)
		}
	}
	require.NoError(c.T, w.Close())
	req, err := http.NewRequest(method, c.Base+"/api/v1"+path, &buf)
	require.NoError(c.T, err)
	req.Header.Set("Content-Type", w.FormDataContentType())
	code, raw := c.do(req)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return code, m
}

// ErrCode extrae error.code de una respuesta de error.
func ErrCode(m map[string]any) string {
	if e, ok := m["error"].(map[string]any); ok {
		s, _ := e["code"].(string)
		return s
	}
	return ""
}

// ---------- Fixtures ----------

func (e *Env) CreateZone(name string) int {
	var id int
	require.NoError(e.T, e.DB.Raw(`INSERT INTO zones (name) VALUES (?) RETURNING id`, name).Scan(&id).Error)
	return id
}

func (e *Env) MakeNeighbors(a, b int) {
	require.NoError(e.T, e.DB.Exec(`INSERT INTO zone_neighbors VALUES (?,?),(?,?)`, a, b, b, a).Error)
}

func slug(name string) string { return regexp.MustCompile(`\W+`).ReplaceAllString(name, "") }

// MarkVerified da por verificado el correo de una cuenta (spec 003).
func (e *Env) MarkVerified(c *Client) {
	require.NoError(e.T, e.DB.Exec(`UPDATE users SET email_verified_at = now() WHERE id = ?`, c.ID).Error)
}

// CreateRider registra una cuenta por la API, ya verificada, con la sesión iniciada.
func (e *Env) CreateRider(name string, zoneID int) *Client {
	c := e.CreateUnverifiedRider(name, zoneID)
	e.MarkVerified(c)
	return c
}

// CreateUnverifiedRider registra una cuenta por la API y deja la sesión iniciada en el cliente devuelto.
func (e *Env) CreateUnverifiedRider(name string, zoneID int) *Client {
	c := e.NewClient()
	code, m := c.JSON("POST", "/auth/register/rider", map[string]any{
		"email": slug(name) + "@test.mx", "password": "clave-segura-1", "displayName": name,
		"label": "ciclista", "phone": "3111234567", "zoneId": zoneID,
	})
	require.Equal(e.T, 201, code, "registro de %s: %v", name, m)
	c.ID = uuid.MustParse(m["id"].(string))
	return c
}

// Relogin vuelve a iniciar sesión (por ejemplo, tras avanzar el reloj más allá de la vigencia de la sesión).
func (e *Env) Relogin(c *Client, name string) {
	code, _ := c.JSON("POST", "/auth/login", map[string]any{"email": slug(name) + "@test.mx", "password": "clave-segura-1"})
	require.Equal(e.T, 200, code)
}

func (e *Env) UnlockByAdmin(c *Client) {
	require.NoError(e.T, e.DB.Exec(`UPDATE users SET unlock_status='admin' WHERE id=?`, c.ID).Error)
}

// CreateUnlockedRider es un ciclista que ya puede publicar y avalar.
func (e *Env) CreateUnlockedRider(name string, zoneID int) *Client {
	c := e.CreateRider(name, zoneID)
	e.UnlockByAdmin(c)
	return c
}

func (e *Env) CreateAdmin() *Client {
	hash, _ := bcrypt.GenerateFromPassword([]byte("admin-clave-1"), bcrypt.MinCost)
	var idText string
	require.NoError(e.T, e.DB.Raw(`INSERT INTO users (email, password_hash, role, status, unlock_status)
		VALUES ('admin@test.mx', ?, 'admin', 'active', 'admin') RETURNING id::text`, string(hash)).Scan(&idText).Error)
	id := uuid.MustParse(idText)
	c := e.NewClient()
	code, _ := c.JSON("POST", "/auth/login", map[string]any{"email": "admin@test.mx", "password": "admin-clave-1"})
	require.Equal(e.T, 200, code)
	c.ID = id
	return c
}

// Jpeg genera una imagen pequeña válida.
func Jpeg() []byte {
	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	for x := 0; x < 64; x++ {
		for y := 0; y < 48; y++ {
			img.Set(x, y, color.RGBA{uint8(x * 4), uint8(y * 5), 120, 255})
		}
	}
	var b bytes.Buffer
	_ = jpeg.Encode(&b, img, nil)
	return b.Bytes()
}

// ReloginAdmin reinicia la sesión del administrador de prueba.
func (e *Env) ReloginAdmin(c *Client) {
	code, _ := c.JSON("POST", "/auth/login", map[string]any{"email": "admin@test.mx", "password": "admin-clave-1"})
	require.Equal(e.T, 200, code)
}
