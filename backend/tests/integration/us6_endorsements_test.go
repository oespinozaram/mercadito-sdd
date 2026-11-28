package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS6_Avales(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	beto := e.CreateUnlockedRider("Beto", tepic)
	caro := e.CreateUnlockedRider("Caro", tepic)
	dani := e.CreateUnlockedRider("Dani", tepic)
	eli := e.CreateRider("Eli", tepic)
	visitor := e.NewClient()
	ep := "/users/" + eli.ID.String() + "/endorsement"

	t.Run("reglas para avalar", func(t *testing.T) {
		code, m := eli.JSON("POST", "/users/"+beto.ID.String()+"/endorsement", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "NOT_UNLOCKED", ErrCode(m), "un usuario bloqueado no puede avalar")

		code, m = beto.JSON("POST", "/users/"+beto.ID.String()+"/endorsement", nil)
		assert.Equal(t, 400, code)
		assert.Equal(t, "CANNOT_ENDORSE_SELF", ErrCode(m))

		shop := e.CreateShop("Bici Nayarit", tepic)
		code, m = beto.JSON("POST", "/users/"+shop.ID.String()+"/endorsement", nil)
		assert.Equal(t, 404, code, "la tienda en revisión no existe públicamente")
		e.ApproveShop(shop)
		code, m = beto.JSON("POST", "/users/"+shop.ID.String()+"/endorsement", nil)
		assert.Equal(t, 400, code)
		assert.Equal(t, "TARGET_NOT_RIDER", ErrCode(m))

		code, _ = visitor.JSON("POST", ep, nil)
		assert.Equal(t, 401, code)
	})

	t.Run("con 3 avales se desbloquea y puede publicar; al retirar uno se bloquea", func(t *testing.T) {
		code, m := beto.JSON("GET", ep, nil)
		require.Equal(t, 200, code)
		assert.Equal(t, false, m["endorsedByMe"])
		assert.Equal(t, true, m["canEndorse"])

		code, m = beto.JSON("POST", ep, nil)
		require.Equal(t, 201, code, m)
		assert.EqualValues(t, 1, m["endorsementCount"])
		code, m = beto.JSON("POST", ep, nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "ALREADY_ENDORSED", ErrCode(m))
		_, m = beto.JSON("GET", ep, nil)
		assert.Equal(t, true, m["endorsedByMe"])
		assert.Equal(t, false, m["canEndorse"])

		_, _ = caro.JSON("POST", ep, nil)
		_, info := eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "locked", info["unlockStatus"])
		assert.EqualValues(t, 1, info["missing"])

		code, _ = dani.JSON("POST", ep, nil)
		require.Equal(t, 201, code)
		_, info = eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "endorsements", info["unlockStatus"])

		id := e.CreateListing(eli, "Mi primera pieza", 10000)

		// Un aval retirado deja a Eli por debajo del mínimo.
		code, _ = caro.JSON("DELETE", ep, nil)
		assert.Equal(t, 204, code)
		_, info = eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "locked", info["unlockStatus"])
		code, m = eli.Multipart("POST", "/listings", map[string]string{
			"title": "Otra pieza", "description": "Descripción suficiente", "category": "accesorio", "condition": "nuevo", "priceCents": "5000",
		}, map[string][][]byte{"photos": {Jpeg()}})
		assert.Equal(t, 403, code, "no puede crear publicaciones nuevas")
		code, _ = visitor.JSON("GET", "/listings/"+id, nil)
		assert.Equal(t, 200, code, "las publicaciones existentes siguen igual")
	})

	t.Run("cambiar el mínimo no desbloquea ni bloquea a nadie de forma retroactiva", func(t *testing.T) {
		admin := e.CreateAdmin()
		code, _ := caro.JSON("POST", ep, nil)
		require.Equal(t, 201, code)
		_, info := eli.JSON("GET", "/me/unlock-status", nil)
		require.Equal(t, "endorsements", info["unlockStatus"])
		code, _ = admin.JSON("PUT", "/admin/settings", map[string]any{
			"minEndorsements": 5, "listingPromoPriceCents": 9900, "shopPromoMonthlyPriceCents": 29900,
			"paymentInstructions": "Transferencia a la cuenta indicada.",
		})
		require.Equal(t, 200, code)
		_, info = eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "endorsements", info["unlockStatus"], "ya desbloqueada: no se recalcula")
	})

	t.Run("el aval se ve en el perfil público y en la publicación", func(t *testing.T) {
		_, p := visitor.JSON("GET", "/users/"+eli.ID.String(), nil)
		assert.EqualValues(t, 3, p["endorsementCount"])
		code, ls := visitor.JSON("GET", "/listings?zones=1", nil)
		require.Equal(t, 200, code)
		first := ls["items"].([]any)[0].(map[string]any)["id"].(string)
		_, d := visitor.JSON("GET", "/listings/"+first, nil)
		assert.EqualValues(t, 3, d["seller"].(map[string]any)["endorsementCount"])
	})

	t.Run("avaladores suspendidos dejan de contar", func(t *testing.T) {
		require.NoError(t, e.DB.Exec(`UPDATE users SET status='suspended' WHERE id=?`, dani.ID).Error)
		e.Cache.Delete(t.Context(), "profile:"+eli.ID.String())
		_, p := visitor.JSON("GET", "/users/"+eli.ID.String(), nil)
		assert.EqualValues(t, 2, p["endorsementCount"])
	})
}
