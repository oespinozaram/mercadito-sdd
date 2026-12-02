package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func shopPromo(t *testing.T, c *Client, title, keywords string, months int) map[string]any {
	t.Helper()
	code, m := c.Multipart("POST", "/shop/promotions", map[string]string{
		"title": title, "description": "Ajustamos y lubricamos tu transmisión en 30 minutos",
		"keywords": keywords, "months": fmt.Sprint(months),
	}, map[string][][]byte{"image": {Jpeg()}})
	require.Equal(t, 201, code, m)
	return m
}

func activate(t *testing.T, admin *Client, id string) {
	t.Helper()
	code, _ := admin.JSON("POST", "/admin/promotions/shop/"+id+"/activate", nil)
	require.Equal(t, 204, code)
}

func TestUS10_Tiendas(t *testing.T) {
	e := NewEnv(t)
	admin := e.CreateAdmin()
	tepic, xalisco, compostela := e.CreateZone("Tepic"), e.CreateZone("Xalisco"), e.CreateZone("Compostela")
	ana := e.CreateUnlockedRider("Ana", tepic)
	shop := e.CreateShop("Bici Nayarit", xalisco)
	visitor := e.NewClient()
	listing := e.CreateListing(ana, "Cadena Shimano 11v", 45000)

	t.Run("en revisión no puede chatear ni promocionar", func(t *testing.T) {
		code, m := shop.JSON("GET", "/auth/me", nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "pending_review", m["status"])
		code, m = shop.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_PENDING_REVIEW", ErrCode(m))
		code, m = shop.Multipart("POST", "/shop/promotions", map[string]string{"title": "Ajuste", "keywords": "cadena", "months": "1"}, nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_PENDING_REVIEW", ErrCode(m))
	})

	t.Run("aprobada: compra por chat, no vende", func(t *testing.T) {
		code, _ := admin.JSON("POST", "/admin/shops/"+shop.ID.String()+"/approve", nil)
		require.Equal(t, 204, code)
		code, m := shop.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 201, code, m)
		code, m = shop.Multipart("POST", "/listings", map[string]string{
			"title": "Cadena", "description": "Una cadena casi nueva", "category": "componente", "condition": "usado", "priceCents": "45000",
		}, map[string][][]byte{"photos": {Jpeg()}})
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_CANNOT_SELL", ErrCode(m))
	})

	t.Run("la solicitud calcula el total y valida los datos", func(t *testing.T) {
		m := shopPromo(t, shop, "Ajuste de cadena", "cadena, ajuste", 2)
		assert.EqualValues(t, 59800, m["totalCents"], "$299.00 × 2 meses")
		assert.Equal(t, "pending", m["status"])

		for name, fields := range map[string]map[string]string{
			"meses fuera de rango": {"title": "Ajuste", "description": "Descripción suficiente", "keywords": "cadena", "months": "13"},
			"sin palabras clave":   {"title": "Ajuste", "description": "Descripción suficiente", "keywords": " ", "months": "1"},
			"título corto":         {"title": "A", "description": "Descripción suficiente", "keywords": "cadena", "months": "1"},
		} {
			code, m := shop.Multipart("POST", "/shop/promotions", fields, map[string][][]byte{"image": {Jpeg()}})
			assert.Equal(t, 400, code, name)
			assert.Equal(t, "VALIDATION", ErrCode(m), name)
		}
		code, _ := shop.Multipart("POST", "/shop/promotions", map[string]string{"title": "Ajuste", "description": "Descripción suficiente", "keywords": "cadena", "months": "1"}, nil)
		assert.Equal(t, 400, code, "sin imagen")
	})

	t.Run("se muestra aparte solo si la búsqueda coincide y la zona está filtrada", func(t *testing.T) {
		z := []int{tepic, xalisco}
		assert.Empty(t, ana.Search(z, "cadena")["shopPromotions"], "pendiente de pago: no se muestra")

		_, pend := admin.List("/admin/promotions?type=shop&status=pending")
		require.NotEmpty(t, pend)
		for _, p := range pend {
			if p["title"] == "Ajuste de cadena" {
				activate(t, admin, p["id"].(string))
			}
		}
		m := ana.Search(z, "CADENA")
		promos := m["shopPromotions"].([]any)
		require.Len(t, promos, 1)
		assert.Equal(t, "Bici Nayarit", promos[0].(map[string]any)["shop"].(map[string]any)["businessName"])
		assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(m), "las publicaciones van aparte de la promoción")

		assert.Len(t, ana.Search(z, "ajuste")["shopPromotions"], 1)
		assert.Empty(t, ana.Search(z, "llanta")["shopPromotions"], "otra búsqueda: sin promoción")
		assert.Empty(t, ana.Search(z, "")["shopPromotions"], "sin texto: sin promoción")
		assert.Empty(t, ana.Search([]int{tepic}, "cadena")["shopPromotions"], "la zona de la tienda no está filtrada")
		assert.Empty(t, ana.Search([]int{compostela}, "cadena")["shopPromotions"])
	})

	t.Run("máximo 3 promociones, la activada más reciente primero", func(t *testing.T) {
		for i := 1; i <= 3; i++ {
			e.Advance(time.Hour)
			m := shopPromo(t, shop, fmt.Sprintf("Servicio %d", i), "cadena", 1)
			activate(t, admin, m["id"].(string))
		}
		e.BumpSearch()
		promos := ana.Search([]int{xalisco}, "cadena")["shopPromotions"].([]any)
		require.Len(t, promos, 3)
		assert.Equal(t, "Servicio 3", promos[0].(map[string]any)["title"])
		assert.Equal(t, "Servicio 1", promos[2].(map[string]any)["title"])
	})

	t.Run("perfil público de la tienda y sus promociones vigentes", func(t *testing.T) {
		code, p := visitor.JSON("GET", "/users/"+shop.ID.String(), nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "Bici Nayarit", p["businessName"])
		assert.Equal(t, "Av. México 123, Centro", p["address"])
		assert.Equal(t, "3119876543", p["phone"])
		assert.NotContains(t, p, "email")
		code, list := visitor.List("/shops/" + shop.ID.String() + "/promotions")
		assert.Equal(t, 200, code)
		assert.Len(t, list, 4)
	})

	t.Run("vence a los 30 días por mes contratado", func(t *testing.T) {
		e.Advance(31 * 24 * time.Hour)
		e.Relogin(ana, "Ana") // las sesiones duran 30 días
		e.BumpSearch()
		promos := ana.Search([]int{xalisco}, "cadena")["shopPromotions"].([]any)
		assert.Len(t, promos, 1, "solo sigue vigente la de 2 meses; las de 1 mes vencieron")
		e.Advance(30 * 24 * time.Hour)
		e.Relogin(ana, "Ana") // las sesiones duran 30 días
		e.BumpSearch()
		assert.Empty(t, ana.Search([]int{xalisco}, "cadena")["shopPromotions"])
	})
}
