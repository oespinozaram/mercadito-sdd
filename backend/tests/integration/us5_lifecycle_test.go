package integration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS5_CicloDeVida(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateRider("Beto", tepic)
	caro := e.CreateRider("Caro", tepic)
	visitor := e.NewClient()
	id := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	_, cb := beto.JSON("POST", "/listings/"+id+"/conversations", nil)
	conv := cb["id"].(string)

	inSearch := func() bool { return len(titles(visitor.Search([]int{tepic}, "cadena"))) == 1 }
	require.True(t, inSearch())

	t.Run("apartar: sale de la búsqueda, no admite chats nuevos y los existentes siguen", func(t *testing.T) {
		code, d := ana.JSON("POST", "/listings/"+id+"/reserve", nil)
		require.Equal(t, 200, code, d)
		assert.Equal(t, "reserved", d["status"])
		assert.False(t, inSearch())

		code, m := caro.JSON("POST", "/listings/"+id+"/conversations", nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "LISTING_NOT_ACTIVE", ErrCode(m))
		code, _ = beto.JSON("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "Paso por ella hoy"})
		assert.Equal(t, 201, code, "la conversación existente sigue activa")

		code, m = ana.JSON("POST", "/listings/"+id+"/reserve", nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "INVALID_TRANSITION", ErrCode(m))
	})

	t.Run("reactivar: vuelve a aparecer", func(t *testing.T) {
		code, d := ana.JSON("POST", "/listings/"+id+"/reactivate", nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "active", d["status"])
		assert.True(t, inSearch())
		code, _ = beto.JSON("POST", "/listings/"+id+"/reactivate", nil)
		assert.Equal(t, 404, code, "solo el dueño cambia el estado")
	})

	t.Run("vender: exige un comprador del chat y deja todo en solo lectura", func(t *testing.T) {
		betoWS := beto.WS()
		code, m := ana.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": caro.ID})
		assert.Equal(t, 400, code)
		assert.Equal(t, "BUYER_NOT_IN_CONVERSATIONS", ErrCode(m))

		e.Advance(time.Second)
		code, d := ana.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": beto.ID})
		require.Equal(t, 200, code, d)
		assert.Equal(t, "sold", d["status"])
		assert.False(t, inSearch())

		ev := betoWS.NextOfType("conversation.readonly")
		assert.Equal(t, "sold", ev["data"].(map[string]any)["listingStatus"])

		code, m = beto.JSON("POST", "/conversations/"+conv+"/messages", map[string]string{"body": "gracias"})
		assert.Equal(t, 409, code)
		assert.Equal(t, "CONVERSATION_READ_ONLY", ErrCode(m))
		code, msgs := beto.List("/conversations/" + conv + "/messages")
		assert.Equal(t, 200, code)
		assert.NotEmpty(t, msgs, "el historial sigue visible para los participantes")
		_, c := beto.JSON("GET", "/conversations/"+conv, nil)
		assert.Equal(t, true, c["readOnly"])

		code, m = ana.JSON("POST", "/listings/"+id+"/close", nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "INVALID_TRANSITION", ErrCode(m))
		code, _ = ana.JSON("PATCH", "/listings/"+id, map[string]any{"priceCents": 1000})
		assert.Equal(t, 409, code, "una publicación vendida no se edita")
	})

	t.Run("historial público en solo lectura y contador de ventas", func(t *testing.T) {
		code, h := visitor.JSON("GET", "/users/"+ana.ID.String()+"/history", nil)
		require.Equal(t, 200, code)
		require.Len(t, h["items"], 1)
		assert.Equal(t, "sold", h["items"].([]any)[0].(map[string]any)["status"])
		_, p := visitor.JSON("GET", "/users/"+ana.ID.String(), nil)
		assert.EqualValues(t, 1, p["salesCount"], "el perfil cacheado se invalida al vender")
	})

	t.Run("cerrar sin venta no registra comprador", func(t *testing.T) {
		other := e.CreateListing(ana, "Llanta 29", 80000)
		code, d := ana.JSON("POST", "/listings/"+other+"/close", nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "closed", d["status"])
		_, h := visitor.JSON("GET", "/users/"+ana.ID.String()+"/history", nil)
		assert.Len(t, h["items"], 2)
		_, p := visitor.JSON("GET", "/users/"+ana.ID.String(), nil)
		assert.EqualValues(t, 1, p["salesCount"])
	})
}
