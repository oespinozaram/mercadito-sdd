package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS1_RegistroYPerfil(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	xalisco := e.CreateZone("Xalisco")

	t.Run("registro válido abre sesión y queda bloqueado para publicar", func(t *testing.T) {
		c := e.NewClient()
		code, m := c.JSON("POST", "/auth/register/rider", map[string]any{
			"email": "Ana@Test.mx", "password": "clave-segura-1", "displayName": "Ana",
			"label": "ciclista", "phone": "311 123 4567", "zoneId": tepic,
		})
		require.Equal(t, 201, code, m)
		assert.Equal(t, "ana@test.mx", m["email"])
		assert.Equal(t, "locked", m["unlockStatus"])
		code, me := c.JSON("GET", "/auth/me", nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "ana@test.mx", me["email"])
	})

	t.Run("zona inexistente o inactiva se rechaza", func(t *testing.T) {
		inactiva := e.CreateZone("Zona Cerrada")
		require.NoError(t, e.DB.Exec(`UPDATE zones SET active=false WHERE id=?`, inactiva).Error)
		for _, z := range []int{9999, inactiva, 0} {
			code, m := e.NewClient().JSON("POST", "/auth/register/rider", map[string]any{
				"email": "x@test.mx", "password": "clave-segura-1", "displayName": "Equis",
				"label": "mecanico", "phone": "3111234567", "zoneId": z,
			})
			assert.Equal(t, 400, code)
			assert.Equal(t, "ZONE_UNAVAILABLE", ErrCode(m))
		}
	})

	t.Run("validaciones y correo repetido", func(t *testing.T) {
		code, m := e.NewClient().JSON("POST", "/auth/register/rider", map[string]any{
			"email": "malo", "password": "corta", "displayName": "A", "label": "ciclista", "phone": "123", "zoneId": tepic,
		})
		assert.Equal(t, 400, code)
		assert.Equal(t, "VALIDATION", ErrCode(m))
		code, m = e.NewClient().JSON("POST", "/auth/register/rider", map[string]any{
			"email": "ana@test.mx", "password": "clave-segura-1", "displayName": "Otra Ana",
			"label": "ciclista", "phone": "3111234567", "zoneId": tepic,
		})
		assert.Equal(t, 409, code)
		assert.Equal(t, "EMAIL_TAKEN", ErrCode(m))
	})

	t.Run("edición de perfil y cambio de zona", func(t *testing.T) {
		c := e.CreateRider("Beto", tepic)
		code, m := c.JSON("PATCH", "/me/profile", map[string]any{"displayName": "Beto Mecánico", "label": "mecanico", "zoneId": xalisco})
		require.Equal(t, 200, code, m)
		assert.Equal(t, "Beto Mecánico", m["profile"].(map[string]any)["displayName"])
		assert.EqualValues(t, xalisco, m["zone"].(map[string]any)["id"])

		code, m = c.JSON("PATCH", "/me/profile", map[string]any{"zoneId": 9999})
		assert.Equal(t, 400, code)
		assert.Equal(t, "VALIDATION", ErrCode(m))

		code, m = c.Multipart("PUT", "/me/photo", nil, map[string][][]byte{"photo": {Jpeg()}})
		require.Equal(t, 200, code, m)
		assert.NotEmpty(t, m["profile"].(map[string]any)["photoUrl"])
		code, m = c.Multipart("PUT", "/me/photo", nil, map[string][][]byte{"photo": {[]byte("no soy imagen")}})
		assert.Equal(t, 400, code)
	})

	t.Run("recuperar contraseña: un solo uso, vence a los 60 min y cierra sesiones", func(t *testing.T) {
		c := e.CreateRider("Caro", tepic)
		anon := e.NewClient()

		code, _ := anon.JSON("POST", "/auth/password/forgot", map[string]any{"email": "nadie@test.mx"})
		assert.Equal(t, 202, code)
		assert.Equal(t, 0, e.Mail.Count(), "no debe enviarse correo a una cuenta inexistente")

		code, _ = anon.JSON("POST", "/auth/password/forgot", map[string]any{"email": "caro@test.mx"})
		assert.Equal(t, 202, code)
		require.Equal(t, 1, e.Mail.Count())
		token := e.Mail.LastToken(t)

		code, m := anon.JSON("POST", "/auth/password/reset", map[string]any{"token": token, "newPassword": "nueva-clave-99"})
		assert.Equal(t, 204, code, m)
		code, m = anon.JSON("POST", "/auth/password/reset", map[string]any{"token": token, "newPassword": "otra-clave-99"})
		assert.Equal(t, 400, code)
		assert.Equal(t, "TOKEN_INVALID_OR_EXPIRED", ErrCode(m))

		code, _ = c.JSON("GET", "/auth/me", nil)
		assert.Equal(t, 401, code, "las sesiones previas deben cerrarse")
		code, _ = anon.JSON("POST", "/auth/login", map[string]any{"email": "caro@test.mx", "password": "clave-segura-1"})
		assert.Equal(t, 401, code)
		code, _ = anon.JSON("POST", "/auth/login", map[string]any{"email": "caro@test.mx", "password": "nueva-clave-99"})
		assert.Equal(t, 200, code)

		// Token vencido con el reloj falso.
		_, _ = anon.JSON("POST", "/auth/password/forgot", map[string]any{"email": "caro@test.mx"})
		expired := e.Mail.LastToken(t)
		e.Clock.Advance(61 * time.Minute)
		code, m = anon.JSON("POST", "/auth/password/reset", map[string]any{"token": expired, "newPassword": "tercera-clave-9"})
		assert.Equal(t, 400, code)
		assert.Equal(t, "TOKEN_INVALID_OR_EXPIRED", ErrCode(m))
	})

	t.Run("perfil público sin correo ni teléfono", func(t *testing.T) {
		c := e.CreateRider("Dani", tepic)
		code, m := e.NewClient().JSON("GET", "/users/"+c.ID.String(), nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "Dani", m["displayName"])
		assert.Equal(t, "ciclista", m["label"])
		assert.Contains(t, m, "zone")
		assert.NotContains(t, m, "email")
		assert.NotContains(t, m, "phone")
		code, _ = e.NewClient().JSON("GET", "/users/00000000-0000-0000-0000-000000000000", nil)
		assert.Equal(t, 404, code)
	})

	t.Run("demasiados intentos de login dan 429", func(t *testing.T) {
		anon := e.NewClient()
		var last int
		for i := 0; i < 12; i++ {
			last, _ = anon.JSON("POST", "/auth/login", map[string]any{"email": "ana@test.mx", "password": "incorrecta"})
		}
		assert.Equal(t, 429, last)
	})

	t.Run("sin cabecera CSRF se rechaza", func(t *testing.T) {
		c := e.NewClient()
		resp, err := c.HC.Post(c.Base+"/api/v1/auth/login", "application/json", nil)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.Equal(t, 403, resp.StatusCode)
	})
}
