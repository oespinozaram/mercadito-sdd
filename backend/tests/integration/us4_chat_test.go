package integration

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS4_Chat(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateRider("Beto", tepic)
	caro := e.CreateRider("Caro", tepic)
	listing := e.CreateListing(ana, "Cadena Shimano 11v", 45000)

	t.Run("reglas para iniciar", func(t *testing.T) {
		code, _ := e.NewClient().JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 401, code)
		code, m := ana.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 400, code)
		assert.Equal(t, "CANNOT_CHAT_OWN_LISTING", ErrCode(m))

		code, c1 := beto.JSON("POST", "/listings/"+listing+"/conversations", nil)
		require.Equal(t, 201, code, c1)
		code, c2 := beto.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 200, code)
		assert.Equal(t, c1["id"], c2["id"], "una sola conversación por comprador y publicación")
	})

	t.Run("mensajes en tiempo real, no leídos y privacidad entre compradores", func(t *testing.T) {
		_, cb := beto.JSON("POST", "/listings/"+listing+"/conversations", nil)
		convBeto := cb["id"].(string)
		_, cc := caro.JSON("POST", "/listings/"+listing+"/conversations", nil)
		convCaro := cc["id"].(string)

		anaWS := ana.WS()
		betoWS := beto.WS()

		e.Advance(time.Second)
		start := time.Now()
		code, m := beto.JSON("POST", "/conversations/"+convBeto+"/messages", map[string]string{"body": "¿Sigue disponible la cadena?"})
		require.Equal(t, 201, code, m)

		ev := anaWS.NextOfType("message.new")
		assert.Less(t, time.Since(start), 3*time.Second)
		assert.Equal(t, "¿Sigue disponible la cadena?", ev["data"].(map[string]any)["message"].(map[string]any)["body"])
		un := anaWS.NextOfType("unread.updated")
		assert.EqualValues(t, 1, un["data"].(map[string]any)["conversationsWithUnread"])

		_, uc := ana.JSON("GET", "/me/unread-count", nil)
		assert.EqualValues(t, 1, uc["conversationsWithUnread"])

		e.Advance(time.Second)
		code, _ = ana.JSON("POST", "/conversations/"+convBeto+"/read", nil)
		assert.Equal(t, 204, code)
		_, uc = ana.JSON("GET", "/me/unread-count", nil)
		assert.EqualValues(t, 0, uc["conversationsWithUnread"])

		e.Advance(time.Second)
		_, _ = ana.JSON("POST", "/conversations/"+convBeto+"/messages", map[string]string{"body": "Sí, $450. ¿Te late en el centro?"})
		betoWS.NextOfType("message.new")
		_, bu := beto.JSON("GET", "/me/unread-count", nil)
		assert.EqualValues(t, 1, bu["conversationsWithUnread"])

		// Privacidad: Caro no ve la conversación de Beto.
		code, m = caro.JSON("GET", "/conversations/"+convBeto+"/messages", nil)
		assert.Equal(t, 404, code, m)
		code, _ = caro.JSON("POST", "/conversations/"+convBeto+"/messages", map[string]string{"body": "intruso"})
		assert.Equal(t, 404, code)
		code, list := caro.List("/conversations")
		assert.Equal(t, 200, code)
		require.Len(t, list, 1)
		assert.Equal(t, convCaro, list[0]["id"])

		// El administrador sí puede leerla (FR-016).
		admin := e.CreateAdmin()
		code, msgs := admin.List("/admin/conversations/" + convBeto + "/messages")
		assert.Equal(t, 200, code)
		assert.Len(t, msgs, 2)

		// El vendedor ve ambas conversaciones de la publicación.
		code, list = ana.List("/conversations?listingId=" + listing)
		assert.Equal(t, 200, code)
		assert.Len(t, list, 2)
	})

	t.Run("historial inalterable y validación del mensaje", func(t *testing.T) {
		_, cb := beto.JSON("POST", "/listings/"+listing+"/conversations", nil)
		conv := cb["id"].(string)
		code, m := beto.JSON("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "   "})
		assert.Equal(t, 400, code)
		assert.Equal(t, "VALIDATION", ErrCode(m))
		code, _ = beto.JSON("DELETE", "/conversations/"+conv+"/messages", nil)
		assert.Contains(t, []int{404, 405}, code, "no existe forma de borrar mensajes")
		code, msgs := beto.List("/conversations/" + conv + "/messages")
		assert.Equal(t, 200, code)
		assert.GreaterOrEqual(t, len(msgs), 2)
	})

	t.Run("tiendas: en revisión no chatean; aprobadas sí", func(t *testing.T) {
		shop := e.CreateShop("Bici Nayarit", tepic)
		code, m := shop.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 403, code)
		assert.Equal(t, "SHOP_PENDING_REVIEW", ErrCode(m))
		e.ApproveShop(shop)
		code, m = shop.JSON("POST", "/listings/"+listing+"/conversations", nil)
		assert.Equal(t, 201, code, m)
	})

	t.Run("no se inician chats nuevos si la publicación no está activa", func(t *testing.T) {
		other := e.CreateListing(ana, "Llanta 29", 80000)
		require.NoError(t, e.DB.Exec(`UPDATE listings SET status='reserved' WHERE id=?`, other).Error)
		code, m := beto.JSON("POST", fmt.Sprintf("/listings/%s/conversations", other), nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "LISTING_NOT_ACTIVE", ErrCode(m))
	})
}
