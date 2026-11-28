package integration

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS3_Publicar(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")

	t.Run("un usuario bloqueado no puede publicar y ve cuántos avales le faltan", func(t *testing.T) {
		c := e.CreateRider("Ana", tepic)
		code, m := c.Multipart("POST", "/listings", map[string]string{
			"title": "Cadena", "description": "Una cadena casi nueva", "category": "componente", "condition": "usado", "priceCents": "45000",
		}, map[string][][]byte{"photos": {Jpeg()}})
		assert.Equal(t, 403, code)
		assert.Equal(t, "NOT_UNLOCKED", ErrCode(m))

		code, info := c.JSON("GET", "/me/unlock-status", nil)
		require.Equal(t, 200, code)
		assert.EqualValues(t, 3, info["missing"])
		assert.EqualValues(t, 3, info["minEndorsements"])
		assert.Equal(t, "locked", info["unlockStatus"])
	})

	t.Run("una tienda no puede crear publicaciones de venta", func(t *testing.T) {
		shop := e.CreateShop("Bici Nayarit", tepic)
		e.ApproveShop(shop)
		code, m := shop.Multipart("POST", "/listings", map[string]string{
			"title": "Cadena", "description": "Una cadena casi nueva", "category": "componente", "condition": "usado", "priceCents": "45000",
		}, map[string][][]byte{"photos": {Jpeg()}})
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_CANNOT_SELL", ErrCode(m))
	})

	t.Run("el administrador desbloquea, revoca y restablece", func(t *testing.T) {
		admin := e.CreateAdmin()
		c := e.CreateRider("Beto", tepic)
		code, m := c.JSON("POST", fmt.Sprintf("/admin/users/%s/unlock", c.ID), map[string]string{"action": "grant"})
		assert.Equal(t, 403, code)
		assert.Equal(t, "ADMIN_ONLY", ErrCode(m))

		code, m = admin.JSON("POST", fmt.Sprintf("/admin/users/%s/unlock", c.ID), map[string]string{"action": "grant"})
		require.Equal(t, 200, code, m)
		assert.Equal(t, "admin", m["unlockStatus"])
		e.CreateListing(c, "Cadena Shimano 11v", 45000)

		code, m = admin.JSON("POST", fmt.Sprintf("/admin/users/%s/unlock", c.ID), map[string]string{"action": "revoke"})
		require.Equal(t, 200, code)
		assert.Equal(t, "revoked", m["unlockStatus"])
		code, m = c.Multipart("POST", "/listings", map[string]string{
			"title": "Otra", "description": "Descripción suficiente", "category": "componente", "condition": "usado", "priceCents": "100",
		}, map[string][][]byte{"photos": {Jpeg()}})
		assert.Equal(t, 403, code)

		code, m = admin.JSON("POST", fmt.Sprintf("/admin/users/%s/unlock", c.ID), map[string]string{"action": "reset"})
		require.Equal(t, 200, code)
		assert.Equal(t, "locked", m["unlockStatus"], "sin avales, el restablecimiento vuelve a bloquear")
	})

	t.Run("crear, validar, editar y eliminar", func(t *testing.T) {
		c := e.CreateUnlockedRider("Caro", tepic)
		id := e.CreateListing(c, "Cadena Shimano 11v", 45000)

		code, d := e.NewClient().JSON("GET", "/listings/"+id, nil)
		require.Equal(t, 200, code)
		assert.EqualValues(t, 45000, d["priceCents"])
		assert.Equal(t, "active", d["status"])
		assert.Len(t, d["photos"], 2)
		seller := d["seller"].(map[string]any)
		assert.NotContains(t, seller, "email")
		assert.NotContains(t, seller, "phone")
		assert.True(t, c.ID.String() == seller["id"])

		bad := func(fields map[string]string, photos int) {
			ph := make([][]byte, photos)
			for i := range ph {
				ph[i] = Jpeg()
			}
			base := map[string]string{"title": "Pieza", "description": "Descripción suficiente", "category": "accesorio", "condition": "nuevo", "priceCents": "1000"}
			for k, v := range fields {
				base[k] = v
			}
			code, m := c.Multipart("POST", "/listings", base, map[string][][]byte{"photos": ph})
			assert.Equal(t, 400, code, fields)
			assert.Equal(t, "VALIDATION", ErrCode(m))
		}
		bad(nil, 0)                                  // sin fotos
		bad(nil, 11)                                 // demasiadas fotos
		bad(map[string]string{"priceCents": "0"}, 1) // precio cero
		bad(map[string]string{"title": "A"}, 1)
		bad(map[string]string{"category": "otra"}, 1)

		code, d = c.JSON("PATCH", "/listings/"+id, map[string]any{"priceCents": 40000, "title": "Cadena Shimano 11v nueva"})
		require.Equal(t, 200, code, d)
		assert.EqualValues(t, 40000, d["priceCents"])

		other := e.CreateUnlockedRider("Dani", tepic)
		code, _ = other.JSON("PATCH", "/listings/"+id, map[string]any{"priceCents": 1})
		assert.Equal(t, 404, code, "otro usuario no puede editar")

		// Eliminar sin conversaciones.
		id2 := e.CreateListing(c, "Para borrar", 100)
		code, _ = c.JSON("DELETE", "/listings/"+id2, nil)
		assert.Equal(t, 204, code)
		code, _ = e.NewClient().JSON("GET", "/listings/"+id2, nil)
		assert.Equal(t, 404, code)

		// Con conversaciones: 409.
		e.AddConversation(id, other)
		code, m := c.JSON("DELETE", "/listings/"+id, nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "LISTING_HAS_CONVERSATIONS", ErrCode(m))
	})

	t.Run("fotos: agregar, quitar y no dejar la publicación sin fotos", func(t *testing.T) {
		c := e.CreateUnlockedRider("Eli", tepic)
		id := e.CreateListing(c, "Con fotos", 5000)
		code, d := c.Multipart("POST", "/listings/"+id+"/photos", nil, map[string][][]byte{"photos": {Jpeg()}})
		require.Equal(t, 200, code, d)
		photos := d["photos"].([]any)
		require.Len(t, photos, 3)
		code, d = c.JSON("DELETE", "/listings/"+id+"/photos/"+photos[0].(map[string]any)["id"].(string), nil)
		require.Equal(t, 200, code)
		require.Len(t, d["photos"], 2)
		assert.EqualValues(t, 0, d["photos"].([]any)[0].(map[string]any)["position"])
	})

	t.Run("mis publicaciones muestra estado", func(t *testing.T) {
		c := e.CreateUnlockedRider("Fer", tepic)
		e.CreateListing(c, "Mía", 100)
		code, list := c.List("/me/listings?status=active")
		require.Equal(t, 200, code)
		require.Len(t, list, 1)
		assert.Equal(t, "active", list[0]["status"])
	})
}
