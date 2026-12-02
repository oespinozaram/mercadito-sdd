package integration

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/mercadito-biker/backend/internal/config"
	"github.com/mercadito-biker/backend/internal/platform/db"
	"github.com/mercadito-biker/backend/migrations"
	"github.com/pressly/goose/v3"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// confirmEmail usa un enlace de verificación desde el cliente indicado.
func confirmEmail(c *Client, token string) (int, map[string]any) {
	return c.JSON("POST", "/auth/verification/confirm", map[string]any{"token": token})
}

// isVerified consulta la propia cuenta.
func isVerified(t *testing.T, c *Client) bool {
	t.Helper()
	code, me := c.JSON("GET", "/auth/me", nil)
	require.Equal(t, 200, code, me)
	require.Contains(t, me, "emailVerified")
	return me["emailVerified"].(bool)
}

// Historia 1 de la spec 003: verificar el correo de la cuenta.
func TestUS11_VerificarCorreo(t *testing.T) {
	t.Run("el registro deja la cuenta sin verificar y envía el correo", func(t *testing.T) {
		e := NewEnv(t)
		tepic := e.CreateZone("Tepic")

		ana := e.NewClient()
		code, m := ana.JSON("POST", "/auth/register/rider", map[string]any{
			"email": "Ana@Test.mx", "password": "clave-segura-1", "displayName": "Ana",
			"label": "mecanico", "phone": "3111234567", "zoneId": tepic,
		})
		require.Equal(t, 201, code, m)
		assert.Equal(t, false, m["emailVerified"])
		assert.False(t, isVerified(t, ana), "la sesión queda abierta")
		require.Equal(t, 1, e.Mail.VerificationCount())
		mail, token := e.Mail.LastVerification(t)
		assert.Equal(t, "ana@test.mx", mail.To)
		assert.Contains(t, mail.Body, "http://localhost:8080/verificar?token="+token)
		assert.Contains(t, mail.Body, "24 horas")
		assert.Contains(t, mail.Body, "ignora este correo")
		assert.Equal(t, 0, e.Mail.Count(), "no se envía ningún otro correo")

		shop := e.CreateUnverifiedShop("Bici Nayarit", tepic)
		assert.False(t, isVerified(t, shop))
		require.Equal(t, 2, e.Mail.VerificationCount())
		mail, _ = e.Mail.LastVerification(t)
		assert.Equal(t, "bicinayarit@tienda.mx", mail.To)
	})

	t.Run("confirmar sin sesión verifica en todos los dispositivos y solo una vez", func(t *testing.T) {
		e := NewEnv(t)
		ana := e.CreateUnverifiedRider("Ana", e.CreateZone("Tepic"))
		token := e.Mail.LastVerificationToken(t)
		phone := e.NewClient()

		code, _ := phone.JSON("GET", "/auth/verification/confirm?token="+token, nil)
		assert.NotEqual(t, 200, code)
		assert.False(t, isVerified(t, ana), "abrir el enlace no basta")

		code, m := confirmEmail(phone, token)
		require.Equal(t, 200, code, m)
		assert.Equal(t, false, m["alreadyVerified"])
		assert.True(t, isVerified(t, ana), "la otra sesión no tiene que volver a entrar")

		code, m = confirmEmail(phone, token)
		require.Equal(t, 200, code, m)
		assert.Equal(t, true, m["alreadyVerified"])
	})

	t.Run("enlace inventado o vacío", func(t *testing.T) {
		e := NewEnv(t)
		ana := e.CreateUnverifiedRider("Ana", e.CreateZone("Tepic"))
		for _, token := range []string{"inventado", ""} {
			code, m := confirmEmail(e.NewClient(), token)
			assert.Equal(t, 400, code)
			assert.Equal(t, "VERIFICATION_LINK_INVALID", ErrCode(m))
		}
		assert.False(t, isVerified(t, ana))
	})

	t.Run("el enlace vence a las 24 horas", func(t *testing.T) {
		e := NewEnv(t)
		tepic := e.CreateZone("Tepic")
		e.CreateUnverifiedRider("Ana", tepic)
		onTime := e.Mail.LastVerificationToken(t)
		e.Advance(time.Minute)
		beto := e.CreateUnverifiedRider("Beto", tepic)
		late := e.Mail.LastVerificationToken(t)

		e.Advance(24*time.Hour - 2*time.Minute) // Ana: 23 h 59 min
		code, _ := confirmEmail(e.NewClient(), onTime)
		assert.Equal(t, 200, code)

		e.Advance(2 * time.Minute) // Beto: 24 h exactas
		code, m := confirmEmail(e.NewClient(), late)
		assert.Equal(t, 400, code)
		assert.Equal(t, "VERIFICATION_LINK_INVALID", ErrCode(m))
		assert.False(t, isVerified(t, beto))
	})

	t.Run("si el envío falla, la cuenta se crea igual", func(t *testing.T) {
		e := NewEnv(t)
		tepic := e.CreateZone("Tepic")
		e.Mail.Fail = true
		ana := e.CreateUnverifiedRider("Ana", tepic) // exige 201
		assert.False(t, isVerified(t, ana))
		e.CreateUnverifiedShop("Bici Nayarit", tepic)
		assert.Equal(t, 0, e.Mail.VerificationCount())
	})

	t.Run("verificar no levanta una suspensión y restablecer no verifica", func(t *testing.T) {
		e := NewEnv(t)
		tepic := e.CreateZone("Tepic")
		ana := e.CreateUnverifiedRider("Ana", tepic)
		token := e.Mail.LastVerificationToken(t)
		require.NoError(t, e.DB.Exec(`UPDATE users SET status='suspended' WHERE id=?`, ana.ID).Error)
		code, _ := confirmEmail(e.NewClient(), token)
		assert.Equal(t, 200, code)
		var status string
		require.NoError(t, e.DB.Raw(`SELECT status::text FROM users WHERE id=?`, ana.ID).Scan(&status).Error)
		assert.Equal(t, "suspended", status)

		e.CreateUnverifiedRider("Beto", tepic)
		anon := e.NewClient()
		anon.JSON("POST", "/auth/password/forgot", map[string]any{"email": "beto@test.mx"})
		code, _ = anon.JSON("POST", "/auth/password/reset", map[string]any{"token": e.Mail.LastToken(t), "newPassword": "nueva-clave-99"})
		require.Equal(t, 204, code)
		code, m := anon.JSON("POST", "/auth/login", map[string]any{"email": "beto@test.mx", "password": "nueva-clave-99"})
		require.Equal(t, 200, code)
		assert.Equal(t, false, m["emailVerified"])
	})

	t.Run("el administrador no verifica y el estado no se muestra a nadie más", func(t *testing.T) {
		e := NewEnv(t)
		admin := e.CreateAdmin()
		ana := e.CreateRider("Ana", e.CreateZone("Tepic"))
		assert.True(t, isVerified(t, admin))
		for _, path := range []string{"/users/" + ana.ID.String(), "/admin/users", "/admin/users/" + ana.ID.String()} {
			code, raw := admin.Raw("GET", path, nil)
			require.Equal(t, 200, code, path)
			assert.NotContains(t, string(raw), "emailVerified", path)
			assert.NotContains(t, string(raw), "email_verified", path)
		}
	})
}

// list pide el listado y exige 200.
func (c *Client) list(query string) map[string]any {
	c.T.Helper()
	code, m := c.JSON("GET", "/listings"+query, nil)
	require.Equal(c.T, 200, code, m)
	return m
}

// Historia 2 de la spec 003: uso limitado mientras no se verifica.
func TestUS11_UsoLimitado(t *testing.T) {
	e := NewEnv(t)
	admin := e.CreateAdmin()
	tepic, xalisco, compostela := e.CreateZone("Tepic"), e.CreateZone("Xalisco"), e.CreateZone("Compostela")
	e.MakeNeighbors(tepic, xalisco)
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateUnlockedRider("Beto", xalisco)
	caro := e.CreateUnlockedRider("Caro", compostela)
	cadena := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	e.Advance(time.Minute)
	e.CreateListing(beto, "Llanta 29 Maxxis", 80000)
	e.Advance(time.Minute)
	e.CreateListing(caro, "Manubrio carbono", 120000)

	nueva := e.CreateUnverifiedRider("Nueva", tepic)
	visitor := e.NewClient()
	z := "zones=" + strconv.Itoa(tepic)

	t.Run("solo la cuenta verificada y el administrador buscan y filtran", func(t *testing.T) {
		for _, c := range []*Client{beto, admin} {
			assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(c.list("?"+z+"&q=cadena")))
			assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(c.list("?"+z)))
			for _, q := range []string{"", "?q=cadena", "?zones="} {
				code, m := c.JSON("GET", "/listings"+q, nil)
				assert.Equal(t, 400, code, q)
				assert.Equal(t, "VALIDATION", ErrCode(m), q)
			}
		}
		for _, q := range []string{"?q=cadena", "?" + z, "?" + z + "&q=cadena", "?zones=abc"} {
			code, m := nueva.JSON("GET", "/listings"+q, nil)
			assert.Equal(t, 403, code, q)
			assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m), q)
			code, m = visitor.JSON("GET", "/listings"+q, nil)
			assert.Equal(t, 401, code, q)
			assert.Equal(t, "AUTH_REQUIRED", ErrCode(m), q)
		}
	})

	t.Run("listado sin buscar: su zona y vecinas, o todas para el visitante", func(t *testing.T) {
		for _, q := range []string{"", "?q=%20%20", "?zones=", "?zones=%20&q="} {
			assert.Equal(t, []string{"Llanta 29 Maxxis", "Cadena Shimano 11v"}, titles(nueva.list(q)), q)
			assert.Equal(t, []string{"Manubrio carbono", "Llanta 29 Maxxis", "Cadena Shimano 11v"}, titles(visitor.list(q)), q)
		}
		assert.Empty(t, visitor.list("")["shopPromotions"])
		assert.NotNil(t, visitor.list("")["shopPromotions"])

		tienda := e.CreateUnverifiedShop("Bici Compostela", compostela)
		assert.Equal(t, []string{"Manubrio carbono"}, titles(tienda.list("")))
	})

	t.Run("promocionadas primero y paginación", func(t *testing.T) {
		require.NoError(t, e.DB.Exec(`INSERT INTO listing_promotions (listing_id, price_cents, status, activated_at, ends_at)
			VALUES (?, 9900, 'active', ?, ?)`, cadena, e.Clock.Now(), e.Clock.Now().Add(30*24*time.Hour)).Error)
		e.BumpSearch()
		assert.Equal(t, "Cadena Shimano 11v", titles(visitor.list(""))[0])
		assert.Equal(t, "Cadena Shimano 11v", titles(nueva.list(""))[0])

		for i := 1; i <= 20; i++ {
			e.CreateListing(caro, "Pedal "+strconv.Itoa(i), 1000)
		}
		p1, p2 := visitor.list("?page=1"), visitor.list("?page=2")
		assert.Len(t, p1["items"], 20)
		assert.Len(t, p2["items"], 3)
		assert.EqualValues(t, 23, p1["total"])
		far := visitor.list("?page=9")
		assert.Empty(t, far["items"])
		assert.EqualValues(t, 23, far["total"], "fuera de rango informa el total real")
		assert.EqualValues(t, 2, nueva.list("?page=1")["total"])
	})

	t.Run("el detalle sigue abierto", func(t *testing.T) {
		for _, c := range []*Client{nueva, visitor} {
			code, d := c.JSON("GET", "/listings/"+cadena, nil)
			assert.Equal(t, 200, code)
			assert.Equal(t, "Cadena Shimano 11v", d["title"])
		}
	})

	profile := []string{
		"/users/" + ana.ID.String(), "/users/" + ana.ID.String() + "/history",
		"/users/" + ana.ID.String() + "/ratings", "/shops/" + ana.ID.String() + "/promotions",
	}

	t.Run("todo lo demás se bloquea", func(t *testing.T) {
		routes := [][2]string{
			{"POST", "/listings"}, {"GET", "/me/listings"}, {"PATCH", "/listings/" + cadena},
			{"PATCH", "/me/profile"}, {"PUT", "/me/photo"},
			{"POST", "/listings/" + cadena + "/conversations"}, {"GET", "/conversations"}, {"GET", "/me/unread-count"},
			{"POST", "/users/" + ana.ID.String() + "/endorsement"}, {"GET", "/me/unlock-status"},
			{"POST", "/reports"}, {"GET", "/me/pending-ratings"}, {"POST", "/listings/" + cadena + "/ratings"},
			{"POST", "/listings/" + cadena + "/promotion-requests"}, {"POST", "/shop/promotions"},
			{"GET", "/me/promotions"}, {"GET", "/payment-info"},
		}
		for _, p := range profile {
			routes = append(routes, [2]string{"GET", p})
		}
		for _, r := range routes {
			var body any
			if r[0] != "GET" {
				body = map[string]any{}
			}
			code, m := nueva.JSON(r[0], r[1], body)
			assert.Equal(t, 403, code, r)
			assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m), r)
		}
		ws := nueva.Send("GET", "/ws", nil, true)
		assert.Equal(t, 403, ws.Code)
		assert.Equal(t, "EMAIL_NOT_VERIFIED", ws.ErrCode())
	})

	t.Run("lo que se conserva", func(t *testing.T) {
		for _, p := range profile {
			code, _ := visitor.Raw("GET", p, nil)
			assert.Equal(t, 200, code, "el visitante sigue viendo %s", p)
		}
		code, _ := nueva.List("/zones")
		assert.Equal(t, 200, code)
		code, _ = nueva.JSON("POST", "/auth/logout", nil)
		assert.Equal(t, 204, code)
		e.Relogin(nueva, "Nueva")
		assert.False(t, isVerified(t, nueva))
		code, m := nueva.JSON("GET", "/listings?q=cadena", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m))
	})

	t.Run("desbloqueada sin verificar no publica; al verificar, sí, con la misma sesión", func(t *testing.T) {
		gus := e.CreateUnverifiedRider("Gus", tepic)
		token := e.Mail.LastVerificationToken(t)
		e.UnlockByAdmin(gus)
		code, m := gus.JSON("POST", "/listings", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m))
		code, _ = confirmEmail(e.NewClient(), token)
		require.Equal(t, 200, code)
		e.CreateListing(gus, "Sillín cómodo", 5000)
		assert.Equal(t, []string{"Sillín cómodo"}, titles(gus.list("?"+z+"&q=sillin")))

		// Verificar no sustituye los avales (FR-018).
		hugo := e.CreateUnverifiedRider("Hugo", tepic)
		code, _ = confirmEmail(e.NewClient(), e.Mail.LastVerificationToken(t))
		require.Equal(t, 200, code)
		code, m = hugo.JSON("POST", "/listings", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "NOT_UNLOCKED", ErrCode(m))
	})

	t.Run("tienda: hacen falta la verificación y la aprobación", func(t *testing.T) {
		chat := "/listings/" + cadena + "/conversations"
		aprobada := e.CreateUnverifiedShop("Tienda Aprobada", tepic)
		token := e.Mail.LastVerificationToken(t)
		e.ApproveShop(aprobada)
		code, m := aprobada.JSON("POST", chat, nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m))
		code, _ = confirmEmail(e.NewClient(), token)
		require.Equal(t, 200, code)
		code, _ = aprobada.JSON("POST", chat, nil)
		assert.Equal(t, 201, code)

		verificada := e.CreateUnverifiedShop("Tienda Verificada", tepic)
		code, m = verificada.JSON("POST", chat, nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "EMAIL_NOT_VERIFIED", ErrCode(m), "sin verificar y en revisión: primero el correo")
		code, _ = confirmEmail(e.NewClient(), e.Mail.LastVerificationToken(t))
		require.Equal(t, 200, code)
		code, m = verificada.JSON("POST", chat, nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_PENDING_REVIEW", ErrCode(m))
	})
}

// rawMultipart envía un formulario sin pasar por Client.Multipart, que completa passwordConfirm.
func (c *Client) rawMultipart(path string, fields map[string]string, logo []byte) (int, map[string]any) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	for k, v := range fields {
		require.NoError(c.T, w.WriteField(k, v))
	}
	fw, err := w.CreateFormFile("logo", "logo.jpg")
	require.NoError(c.T, err)
	_, _ = fw.Write(logo)
	require.NoError(c.T, w.Close())
	req, err := http.NewRequest("POST", c.Base+"/api/v1"+path, &buf)
	require.NoError(c.T, err)
	req.Header.Set("Content-Type", w.FormDataContentType())
	code, raw := c.do(req)
	m := map[string]any{}
	_ = json.Unmarshal(raw, &m)
	return code, m
}

func errFields(m map[string]any) map[string]any {
	f, _ := m["error"].(map[string]any)["fields"].(map[string]any)
	return f
}

// Historia 3 de la spec 003: confirmar la contraseña al registrarse.
func TestUS11_ConfirmarContrasena(t *testing.T) {
	const pass = "clave-segura-1"
	const mismatch = "Las contraseñas no coinciden."
	uploads := t.TempDir()
	e := NewEnvWithConfig(t, config.Config{RateLimits: HighLimits}, WithUploads(uploads))
	tepic := e.CreateZone("Tepic")

	// confirm nil = el dato no se envía.
	rider := func(password string, confirm *string) (int, map[string]any) {
		body := map[string]any{"email": "ana@test.mx", "password": password, "displayName": "Ana",
			"label": "ciclista", "phone": "3111234567", "zoneId": tepic}
		if confirm != nil {
			body["passwordConfirm"] = *confirm
		}
		code, raw := e.NewClient().Raw("POST", "/auth/register/rider", body)
		m := map[string]any{}
		_ = json.Unmarshal(raw, &m)
		return code, m
	}
	shop := func(password string, confirm *string) (int, map[string]any) {
		fields := map[string]string{"email": "tienda@test.mx", "password": password, "businessName": "Bici Nayarit",
			"address": "Av. México 123, Centro", "phone": "3119876543", "zoneId": strconv.Itoa(tepic)}
		if confirm != nil {
			fields["passwordConfirm"] = *confirm
		}
		return e.NewClient().rawMultipart("/auth/register/shop", fields, Jpeg())
	}
	str := func(s string) *string { return &s }

	for name, register := range map[string]func(string, *string) (int, map[string]any){"ciclista": rider, "tienda": shop} {
		t.Run(name, func(t *testing.T) {
			var before int64
			require.NoError(t, e.DB.Raw(`SELECT count(*) FROM users`).Scan(&before).Error)
			mails := e.Mail.VerificationCount()
			for _, c := range []*string{nil, str(""), str("otra-clave-2"), str(pass + " "), str("Clave-segura-1")} {
				code, m := register(pass, c)
				require.Equal(t, 400, code, m)
				assert.Equal(t, "VALIDATION", ErrCode(m))
				assert.Equal(t, map[string]any{"passwordConfirm": mismatch}, errFields(m))
			}
			code, m := register("corta", str("corta"))
			assert.Equal(t, 400, code)
			assert.Len(t, errFields(m), 1)
			assert.Contains(t, errFields(m), "password", "iguales pero cortas: el error de longitud de siempre")

			var after int64
			require.NoError(t, e.DB.Raw(`SELECT count(*) FROM users`).Scan(&after).Error)
			assert.Equal(t, before, after, "no se crea ninguna cuenta")
			assert.Equal(t, mails, e.Mail.VerificationCount(), "no se envía ningún correo")
			files, err := os.ReadDir(uploads)
			require.NoError(t, err)
			assert.Empty(t, files, "no se guarda el logotipo")

			code, m = register(pass, str(pass))
			require.Equal(t, 201, code, m)
			if name == "tienda" { // deja la carpeta vacía para el otro caso
				files, _ = os.ReadDir(uploads)
				require.NotEmpty(t, files)
				for _, f := range files {
					require.NoError(t, os.Remove(filepath.Join(uploads, f.Name())))
				}
			}
		})
	}
}

func resend(c *Client) Resp {
	return c.Send("POST", "/api/v1/auth/verification/resend", nil, true)
}

// Historia 4 de la spec 003: reenviar el correo de verificación.
func TestUS11_Reenviar(t *testing.T) {
	withLimits := func(t *testing.T, v config.VerifyLimits, opts ...EnvOption) (*Env, int) {
		e := NewEnvWithConfig(t, config.Config{RateLimits: HighLimits, VerifyLimits: v}, opts...)
		return e, e.CreateZone("Tepic")
	}

	t.Run("envía un enlace nuevo y el anterior deja de servir", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{})
		ana := e.CreateUnverifiedRider("Ana", tepic)
		first := e.Mail.LastVerificationToken(t)
		require.Equal(t, 204, resend(ana).Code)
		require.Equal(t, 2, e.Mail.VerificationCount())
		mail, second := e.Mail.LastVerification(t)
		assert.Equal(t, "ana@test.mx", mail.To)

		code, m := confirmEmail(e.NewClient(), first)
		assert.Equal(t, 400, code)
		assert.Equal(t, "VERIFICATION_LINK_INVALID", ErrCode(m))
		code, _ = confirmEmail(e.NewClient(), second)
		assert.Equal(t, 200, code)
	})

	t.Run("dos reenvíos simultáneos: solo un enlace sirve", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{})
		ana := e.CreateUnverifiedRider("Ana", tepic)
		codes := make(chan int, 2)
		for range 2 {
			go func() { codes <- resend(ana).Code }()
		}
		assert.Equal(t, 204, <-codes)
		assert.Equal(t, 204, <-codes)
		require.Equal(t, 3, e.Mail.VerificationCount())
		valid := 0
		for _, mail := range e.Mail.Verifications {
			code, m := confirmEmail(e.NewClient(), tokenRe.FindStringSubmatch(mail.Body)[1])
			if code == 200 {
				assert.Equal(t, false, m["alreadyVerified"])
				valid++
			}
		}
		assert.Equal(t, 1, valid)
	})

	t.Run("límite por cuenta: 3 por hora, sin contar el del registro", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{})
		ana, beto := e.CreateUnverifiedRider("Ana", tepic), e.CreateUnverifiedRider("Beto", tepic)
		for range 3 {
			require.Equal(t, 204, resend(ana).Code)
		}
		last := e.Mail.LastVerificationToken(t)
		r := resend(ana)
		assertRateLimited(t, r)
		assert.Greater(t, r.RetryAfter(), 0)
		assert.Equal(t, 5, e.Mail.VerificationCount(), "2 registros y 3 reenvíos")
		assert.Equal(t, 204, resend(beto).Code, "otra cuenta no se afecta")
		code, _ := confirmEmail(e.NewClient(), last)
		assert.Equal(t, 200, code, "el rechazo no invalida el último enlace")
	})

	t.Run("límite por red: el intento que frenó la cuenta no cuenta", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{EmailPerHour: 1, IPPerHour: 2})
		ana, beto, caro := e.CreateUnverifiedRider("Ana", tepic), e.CreateUnverifiedRider("Beto", tepic), e.CreateUnverifiedRider("Caro", tepic)
		require.Equal(t, 204, resend(ana).Code)
		assertRateLimited(t, resend(ana))
		assertRateLimited(t, resend(ana))
		require.Equal(t, 204, resend(beto).Code)
		assertRateLimited(t, resend(caro))
	})

	t.Run("tope diario: la cuenta se crea sin correo y la recuperación no se detiene", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{EmailsPerDay: 2})
		e.CreateUnverifiedRider("Ana", tepic)
		e.CreateUnverifiedShop("Bici Nayarit", tepic)
		caro := e.CreateUnverifiedRider("Caro", tepic) // exige 201
		assert.Equal(t, 2, e.Mail.VerificationCount())

		hash := func() (h []byte) {
			require.NoError(t, e.DB.Raw(`SELECT token_hash FROM email_verifications WHERE user_id = ?`, caro.ID).Row().Scan(&h))
			return h
		}
		before := hash()
		r := resend(caro)
		assertRateLimited(t, r)
		assert.Greater(t, r.RetryAfter(), 3600, "la espera es hasta el fin de la ventana de 24 h")
		assert.Equal(t, before, hash(), "su enlace no cambia")
		assert.Equal(t, 2, e.Mail.VerificationCount())

		code, _ := e.NewClient().JSON("POST", "/auth/password/forgot", map[string]any{"email": "ana@test.mx"})
		assert.Equal(t, 202, code)
		assert.Equal(t, 1, e.Mail.Count())
	})

	t.Run("los reenvíos frenados no gastan el tope diario", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{EmailPerHour: 1, IPPerHour: 1, EmailsPerDay: 4})
		ana, beto := e.CreateUnverifiedRider("Ana", tepic), e.CreateUnverifiedRider("Beto", tepic) // 2
		require.Equal(t, 204, resend(ana).Code)                                                    // 3
		for range 3 {
			assertRateLimited(t, resend(ana)) // cuenta
		}
		assertRateLimited(t, resend(beto))     // red
		e.CreateUnverifiedRider("Caro", tepic) // 4
		assert.Equal(t, 4, e.Mail.VerificationCount())
	})

	t.Run("verificada no envía ni cuenta; sin sesión, 401", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{EmailPerHour: 1, IPPerHour: 1})
		ana := e.CreateRider("Ana", tepic)
		for range 3 {
			assert.Equal(t, 204, resend(ana).Code)
		}
		assert.Equal(t, 1, e.Mail.VerificationCount(), "solo el del registro")
		beto := e.CreateUnverifiedRider("Beto", tepic)
		assert.Equal(t, 204, resend(beto).Code, "la red no gastó su límite")
		assert.Equal(t, 401, resend(e.NewClient()).Code)
	})

	t.Run("sin Redis deja pasar", func(t *testing.T) {
		e, tepic := withLimits(t, config.VerifyLimits{EmailPerHour: 1, IPPerHour: 1, EmailsPerDay: 1}, WithoutRedis())
		ana := e.CreateUnverifiedRider("Ana", tepic)
		for range 3 {
			assert.Equal(t, 204, resend(ana).Code)
		}
		assert.Equal(t, 4, e.Mail.VerificationCount())
	})

	t.Run("no interfiere con el límite de restablecimiento", func(t *testing.T) {
		limits := HighLimits
		limits.ResetEmailPerHour = 1
		e := NewEnvWithConfig(t, config.Config{RateLimits: limits})
		ana := e.CreateUnverifiedRider("Ana", e.CreateZone("Tepic"))
		for range 3 {
			require.Equal(t, 204, resend(ana).Code)
		}
		e.NewClient().JSON("POST", "/auth/password/forgot", map[string]any{"email": "ana@test.mx"})
		assert.Equal(t, 1, e.Mail.Count())
	})
}

// Historia 5 de la spec 003: las cuentas que ya existían quedan verificadas (FR-020, SC-009).
func TestUS11_CuentasAnteriores(t *testing.T) {
	main, err := db.Open(pgDSN)
	require.NoError(t, err)
	mainSQL, err := main.DB()
	require.NoError(t, err)
	defer mainSQL.Close()
	const name = "mb_anterior"
	require.NoError(t, main.Exec("DROP DATABASE IF EXISTS "+name).Error)
	require.NoError(t, main.Exec("CREATE DATABASE "+name).Error)
	defer main.Exec("DROP DATABASE IF EXISTS " + name)

	u, err := url.Parse(pgDSN)
	require.NoError(t, err)
	u.Path = "/" + name
	g, err := db.Open(u.String())
	require.NoError(t, err)
	sqlDB, err := g.DB()
	require.NoError(t, err)
	defer sqlDB.Close()
	goose.SetBaseFS(migrations.FS)
	require.NoError(t, goose.SetDialect("postgres"))
	require.NoError(t, goose.UpTo(sqlDB, ".", 5))

	require.NoError(t, g.Exec(`INSERT INTO zones (name) VALUES ('Tepic')`).Error)
	require.NoError(t, g.Exec(`INSERT INTO users (email, password_hash, role, status, zone_id, unlock_status) VALUES
		('ciclista@test.mx', 'x', 'rider', 'active', 1, 'admin'),
		('mecanico@test.mx', 'x', 'rider', 'active', 1, 'locked'),
		('tienda@test.mx', 'x', 'shop', 'pending_review', 1, 'locked'),
		('suspendida@test.mx', 'x', 'rider', 'suspended', 1, 'endorsements'),
		('admin@test.mx', 'x', 'admin', 'active', NULL, 'admin')`).Error)
	require.NoError(t, g.Exec(`INSERT INTO listings (seller_id, zone_id, title, description, category, condition, price_cents)
		SELECT id, 1, 'Cadena', 'Una cadena en buen estado', 'componente', 'usado', 1000 FROM users WHERE email = 'ciclista@test.mx'`).Error)
	require.NoError(t, g.Exec(`INSERT INTO endorsements (endorser_id, endorsee_id)
		SELECT a.id, b.id FROM users a, users b WHERE a.email = 'ciclista@test.mx' AND b.email = 'mecanico@test.mx'`).Error)

	snapshot := func() string {
		var s string
		require.NoError(t, g.Raw(`SELECT
			(SELECT string_agg(email || ':' || role || ':' || status || ':' || unlock_status, ',' ORDER BY email) FROM users)
			|| '|' || (SELECT string_agg(to_jsonb(l)::text, ',') FROM listings l)
			|| '|' || (SELECT string_agg(to_jsonb(e)::text, ',') FROM endorsements e)`).Scan(&s).Error)
		return s
	}
	count := func(where string) (n int64) {
		require.NoError(t, g.Raw(`SELECT count(*) FROM users WHERE `+where).Scan(&n).Error)
		return n
	}
	before := snapshot()

	require.NoError(t, goose.UpTo(sqlDB, ".", 6))
	assert.EqualValues(t, 5, count("email_verified_at IS NOT NULL"), "todas quedan verificadas")
	assert.Equal(t, before, snapshot(), "nada más cambia")

	require.NoError(t, g.Exec(`INSERT INTO users (email, password_hash, role, zone_id) VALUES ('nueva@test.mx', 'x', 'rider', 1)`).Error)
	assert.EqualValues(t, 1, count("email_verified_at IS NULL"), "una cuenta nueva nace sin verificar")

	require.NoError(t, goose.DownTo(sqlDB, ".", 5))
	require.NoError(t, goose.UpTo(sqlDB, ".", 6))
	assert.EqualValues(t, 6, count("email_verified_at IS NOT NULL"))
}
