package integration

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// La tienda (en "Mis promociones") y el administrador (al revisar) ven la imagen de la promoción;
// las promociones de publicación no traen imagen propia.
func TestPromocionDeTiendaConImagen(t *testing.T) {
	e := NewEnv(t)
	admin := e.CreateAdmin()
	xalisco := e.CreateZone("Xalisco")
	ana := e.CreateUnlockedRider("Ana", xalisco)
	shop := e.CreateShop("Bici Nayarit", xalisco)
	e.ApproveShop(shop)
	id := shopPromo(t, shop, "Ajuste de cadena", "cadena", 1)["id"].(string)
	listing := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	code, m := ana.JSON("POST", "/listings/"+listing+"/promotion-requests", nil)
	require.Equal(t, 201, code, m)

	imageOf := func(list []map[string]any, title string) (string, bool) {
		for _, p := range list {
			if p["title"] == title {
				url, ok := p["imageUrl"].(string)
				return url, ok
			}
		}
		t.Fatalf("no está la promoción %q en %v", title, list)
		return "", false
	}

	code, mine := shop.List("/me/promotions")
	require.Equal(t, 200, code)
	url, ok := imageOf(mine, "Ajuste de cadena")
	require.True(t, ok, "la promoción de tienda trae imageUrl")
	assert.True(t, strings.HasPrefix(url, "/uploads/"), url)

	resp, err := http.Get(e.Server.URL + url)
	require.NoError(t, err)
	resp.Body.Close()
	assert.Equal(t, 200, resp.StatusCode, "la imagen se sirve")
	assert.Equal(t, "image/jpeg", resp.Header.Get("Content-Type"))

	code, pend := admin.List("/admin/promotions?status=pending")
	require.Equal(t, 200, code)
	adminURL, ok := imageOf(pend, "Ajuste de cadena")
	assert.True(t, ok)
	assert.Equal(t, url, adminURL)
	_, ok = imageOf(pend, "Cadena Shimano 11v")
	assert.False(t, ok, "la promoción de publicación no trae imageUrl")

	activate(t, admin, id)
	_, mine = shop.List("/me/promotions")
	got, _ := imageOf(mine, "Ajuste de cadena")
	assert.Equal(t, url, got, "sigue igual ya vigente")
}
