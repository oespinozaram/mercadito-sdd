package integration

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Principio V y FR-006/FR-008: ni el correo ni el teléfono de un ciclista/mecánico salen en vistas públicas.
func TestPrivacidad_NoSeExponenDatosPersonales(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateRider("Beto", tepic)
	shop := e.CreateShop("Bici Nayarit", tepic)
	e.ApproveShop(shop)
	visitor := e.NewClient()

	id := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	_, c := beto.JSON("POST", "/listings/"+id+"/conversations", nil)
	beto.JSON("POST", "/conversations/"+c["id"].(string)+"/messages", map[string]string{"body": "Hola, ¿sigue disponible?"})
	ana.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": beto.ID})
	ana.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 5, "comment": "Buen comprador"})

	secrets := []string{"ana@test.mx", "beto@test.mx", "bicinayarit@tienda.mx", "3111234567", "password", "token_hash"}
	public := []string{
		"/zones", "/listings?zones=1", "/listings/" + id,
		"/users/" + ana.ID.String(), "/users/" + beto.ID.String(), "/users/" + shop.ID.String(),
		"/users/" + ana.ID.String() + "/history", "/users/" + ana.ID.String() + "/ratings",
		"/shops/" + shop.ID.String() + "/promotions",
	}
	for _, path := range public {
		code, raw := visitor.Raw("GET", path, nil)
		require.Equal(t, 200, code, path)
		for _, s := range secrets {
			assert.False(t, strings.Contains(strings.ToLower(string(raw)), s), "%s expone %q", path, s)
		}
	}

	t.Run("el teléfono del negocio de una tienda sí es público (FR-007)", func(t *testing.T) {
		_, raw := visitor.Raw("GET", "/users/"+shop.ID.String(), nil)
		assert.Contains(t, string(raw), "3119876543")
	})

	t.Run("los eventos de tiempo real no llevan datos privados", func(t *testing.T) {
		ws := ana.WS()
		_, c2 := e.CreateRider("Caro", tepic).JSON("GET", "/auth/me", nil)
		_ = c2
		other := e.CreateListing(e.CreateUnlockedRider("Dani", tepic), "Llanta", 1000)
		_ = other
		caro := e.CreateRider("Gus", tepic)
		id2 := e.CreateListing(ana, "Pedales", 2000)
		_, cv := caro.JSON("POST", "/listings/"+id2+"/conversations", nil)
		caro.JSON("POST", "/conversations/"+cv["id"].(string)+"/messages", map[string]string{"body": "¿Cuánto es lo menos?"})
		ev := ws.NextOfType("message.new")
		for k, v := range ev["data"].(map[string]any)["message"].(map[string]any) {
			assert.NotContains(t, strings.ToLower(k+toStr(v)), "@test.mx")
		}
	})

	t.Run("un usuario no ve el teléfono ni el correo de otro en su perfil privado", func(t *testing.T) {
		_, me := beto.JSON("GET", "/auth/me", nil)
		assert.Equal(t, "beto@test.mx", me["email"], "solo ve el propio")
		_, raw := beto.Raw("GET", "/users/"+ana.ID.String(), nil)
		assert.NotContains(t, string(raw), "ana@test.mx")
	})
}

func toStr(v any) string {
	s, _ := v.(string)
	return s
}
