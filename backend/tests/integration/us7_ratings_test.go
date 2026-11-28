package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS7_Calificaciones(t *testing.T) {
	e := NewEnv(t)
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateRider("Beto", tepic)
	caro := e.CreateRider("Caro", tepic)
	visitor := e.NewClient()
	id := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	beto.JSON("POST", "/listings/"+id+"/conversations", nil)

	t.Run("no se califica algo que no se vendió", func(t *testing.T) {
		code, m := beto.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 5})
		assert.Equal(t, 403, code, "Beto aún no es comprador")
		assert.Equal(t, "NOT_A_PARTICIPANT", ErrCode(m))
		code, m = ana.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 5})
		assert.Equal(t, 409, code)
	})

	code, _ := ana.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": beto.ID})
	require.Equal(t, 200, code)

	t.Run("ambos ven la calificación pendiente", func(t *testing.T) {
		for _, c := range []*Client{ana, beto} {
			code, list := c.List("/me/pending-ratings")
			require.Equal(t, 200, code)
			require.Len(t, list, 1)
		}
		_, list := caro.List("/me/pending-ratings")
		assert.Empty(t, list)
	})

	t.Run("calificar actualiza el promedio y solo se hace una vez", func(t *testing.T) {
		code, m := beto.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 5, "comment": "Todo en orden, muy puntual"})
		require.Equal(t, 201, code, m)
		code, m = ana.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 4})
		require.Equal(t, 201, code, m)

		code, m = beto.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 1})
		assert.Equal(t, 409, code)
		assert.Equal(t, "ALREADY_RATED", ErrCode(m))
		code, m = caro.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 1})
		assert.Equal(t, 403, code)
		assert.Equal(t, "NOT_A_PARTICIPANT", ErrCode(m))

		_, p := visitor.JSON("GET", "/users/"+ana.ID.String(), nil)
		assert.EqualValues(t, 5, p["ratingAvg"])
		assert.EqualValues(t, 1, p["ratingCount"])
		_, p = visitor.JSON("GET", "/users/"+beto.ID.String(), nil)
		assert.EqualValues(t, 4, p["ratingAvg"])

		code, rs := visitor.JSON("GET", "/users/"+ana.ID.String()+"/ratings", nil)
		require.Equal(t, 200, code)
		first := rs["items"].([]any)[0].(map[string]any)
		assert.Equal(t, "Todo en orden, muy puntual", first["comment"])
		assert.Equal(t, "Beto", first["raterName"])

		_, list := ana.List("/me/pending-ratings")
		assert.Empty(t, list)
	})

	t.Run("validación de estrellas", func(t *testing.T) {
		id2 := e.CreateListing(ana, "Llanta", 1000)
		beto.JSON("POST", "/listings/"+id2+"/conversations", nil)
		ana.JSON("POST", "/listings/"+id2+"/sell", map[string]any{"buyerId": beto.ID})
		for _, s := range []int{0, 6} {
			code, m := beto.JSON("POST", "/listings/"+id2+"/ratings", map[string]any{"stars": s})
			assert.Equal(t, 400, code)
			assert.Equal(t, "VALIDATION", ErrCode(m))
		}
	})

	t.Run("una tienda compradora recibe su calificación", func(t *testing.T) {
		shop := e.CreateShop("Bici Nayarit", tepic)
		e.ApproveShop(shop)
		id3 := e.CreateListing(ana, "Cassette", 20000)
		code, _ := shop.JSON("POST", "/listings/"+id3+"/conversations", nil)
		require.Equal(t, 201, code)
		ana.JSON("POST", "/listings/"+id3+"/sell", map[string]any{"buyerId": shop.ID})
		code, _ = ana.JSON("POST", "/listings/"+id3+"/ratings", map[string]any{"stars": 5})
		require.Equal(t, 201, code)
		_, p := visitor.JSON("GET", "/users/"+shop.ID.String(), nil)
		assert.EqualValues(t, 5, p["ratingAvg"])
	})
}
