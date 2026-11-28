package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS9_PromocionDePublicacion(t *testing.T) {
	e := NewEnv(t)
	admin := e.CreateAdmin()
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateUnlockedRider("Beto", tepic)
	visitor := e.NewClient()

	cadena := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	e.Advance(time.Minute)
	e.CreateListing(beto, "Cadena KMC 10v", 30000) // más reciente: va primero sin promoción

	t.Run("la solicitud copia el precio vigente y queda pendiente", func(t *testing.T) {
		code, m := ana.JSON("POST", "/listings/"+cadena+"/promotion-requests", nil)
		require.Equal(t, 201, code, m)
		assert.Equal(t, "pending", m["status"])
		assert.EqualValues(t, 9900, m["priceCents"])
		assert.NotEmpty(t, m["paymentInstructions"])

		code, m = ana.JSON("POST", "/listings/"+cadena+"/promotion-requests", nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "PROMOTION_ALREADY_PENDING", ErrCode(m))
		code, _ = beto.JSON("POST", "/listings/"+cadena+"/promotion-requests", nil)
		assert.Equal(t, 404, code, "solo el dueño solicita")

		// Antes de activarla no cambia el orden.
		assert.Equal(t, []string{"Cadena KMC 10v", "Cadena Shimano 11v"}, titles(visitor.Search([]int{tepic}, "cadena")))
		_, mine := ana.List("/me/promotions")
		require.Len(t, mine, 1)
		assert.Equal(t, "pending", mine[0]["derivedStatus"])
	})

	t.Run("al activarla va primero por 30 días y luego vuelve al orden normal", func(t *testing.T) {
		_, pend := admin.List("/admin/promotions?type=listing&status=pending")
		require.Len(t, pend, 1)
		code, _ := admin.JSON("POST", "/admin/promotions/listing/"+pend[0]["id"].(string)+"/activate", nil)
		require.Equal(t, 204, code)

		m := visitor.Search([]int{tepic}, "cadena")
		assert.Equal(t, []string{"Cadena Shimano 11v", "Cadena KMC 10v"}, titles(m))
		assert.Equal(t, true, m["items"].([]any)[0].(map[string]any)["isPromoted"])

		_, act := admin.List("/admin/promotions?type=listing&status=active")
		require.Len(t, act, 1)
		ends, _ := time.Parse(time.RFC3339, act[0]["endsAt"].(string))
		assert.WithinDuration(t, e.Clock.Now().Add(30*24*time.Hour), ends, time.Minute)

		e.Advance(30*24*time.Hour + time.Hour)
		e.BumpSearch()
		e.Relogin(ana, "Ana")
		e.ReloginAdmin(admin)
		assert.Equal(t, []string{"Cadena KMC 10v", "Cadena Shimano 11v"}, titles(visitor.Search([]int{tepic}, "cadena")))
		_, mine := ana.List("/me/promotions")
		assert.Equal(t, "expired", mine[0]["derivedStatus"])
		_, exp := admin.List("/admin/promotions?status=expired")
		assert.Len(t, exp, 1)
	})

	t.Run("se puede volver a contratar; vender la publicación la saca de la búsqueda; rechazar funciona", func(t *testing.T) {
		code, m := ana.JSON("POST", "/listings/"+cadena+"/promotion-requests", nil)
		require.Equal(t, 201, code, m)
		ad := admin
		_, pend := ad.List("/admin/promotions?status=pending")
		require.Len(t, pend, 1)
		code, _ = ad.JSON("POST", "/admin/promotions/listing/"+pend[0]["id"].(string)+"/reject", nil)
		assert.Equal(t, 204, code)
		_, mine := ana.List("/me/promotions")
		assert.Equal(t, "rejected", mine[0]["derivedStatus"])

		ana.JSON("POST", "/listings/"+cadena+"/reserve", nil)
		code, m = ana.JSON("POST", "/listings/"+cadena+"/promotion-requests", nil)
		assert.Equal(t, 409, code, "solo se promocionan publicaciones activas")
	})
}
