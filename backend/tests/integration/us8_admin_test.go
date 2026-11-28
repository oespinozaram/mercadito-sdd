package integration

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUS8_Administracion(t *testing.T) {
	e := NewEnv(t)
	admin := e.CreateAdmin()
	tepic := e.CreateZone("Tepic")
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateRider("Beto", tepic)
	visitor := e.NewClient()

	t.Run("zonas: alta, vecinas recíprocas y no se borra una zona con usuarios", func(t *testing.T) {
		code, z := admin.JSON("POST", "/admin/zones", map[string]string{"name": "Xalisco"})
		require.Equal(t, 201, code, z)
		xal := int(z["id"].(float64))
		code, _ = admin.JSON("PUT", fmt.Sprintf("/admin/zones/%d/neighbors", xal), map[string]any{"neighborIds": []int{tepic}})
		require.Equal(t, 204, code)
		code, zs := e.NewClient().List("/zones")
		require.Equal(t, 200, code)
		for _, z := range zs {
			if int(z["id"].(float64)) == tepic {
				assert.Equal(t, []any{float64(xal)}, z["neighborIds"], "la relación es recíproca")
			}
		}
		code, m := admin.JSON("DELETE", fmt.Sprintf("/admin/zones/%d", tepic), nil)
		assert.Equal(t, 409, code)
		assert.Equal(t, "ZONE_HAS_USERS", ErrCode(m))
		code, _ = admin.JSON("DELETE", fmt.Sprintf("/admin/zones/%d", xal), nil)
		assert.Equal(t, 204, code)
		code, m = admin.JSON("POST", "/admin/zones", map[string]string{"name": "Tepic"})
		assert.Equal(t, 400, code, "nombre repetido")
		code, _ = ana.JSON("GET", "/admin/zones", nil)
		assert.Equal(t, 403, code)
	})

	t.Run("reportar, ocultar publicación y resolver", func(t *testing.T) {
		id := e.CreateListing(ana, "Cadena sospechosa", 100)
		code, _ := beto.JSON("POST", "/reports", map[string]any{"targetType": "listing", "targetId": id, "reason": "Parece una estafa, el precio es irreal"})
		require.Equal(t, 201, code)
		code, m := beto.JSON("POST", "/reports", map[string]any{"targetType": "listing", "targetId": id, "reason": "corto"})
		assert.Equal(t, 400, code, m)

		code, list := admin.List("/admin/reports?status=open")
		require.Equal(t, 200, code)
		require.Len(t, list, 1)
		assert.Equal(t, "Cadena sospechosa", list[0]["targetLabel"])
		repID := list[0]["id"].(string)

		code, _ = admin.JSON("POST", "/admin/listings/"+id+"/hide", nil)
		require.Equal(t, 204, code)
		assert.Empty(t, titles(visitor.Search([]int{tepic}, "")))
		code, _ = visitor.JSON("GET", "/listings/"+id, nil)
		assert.Equal(t, 404, code)
		code, _ = admin.JSON("GET", "/listings/"+id, nil)
		assert.Equal(t, 200, code, "el administrador sí la ve")
		_, mine := ana.List("/me/listings")
		assert.Equal(t, true, mine[0]["moderationHidden"])

		code, _ = admin.JSON("POST", "/admin/reports/"+repID+"/resolve", map[string]string{"resolution": "confirmed_fraud"})
		require.Equal(t, 204, code)
		_, open := admin.List("/admin/reports?status=open")
		assert.Empty(t, open)
		code, _ = admin.JSON("POST", "/admin/listings/"+id+"/unhide", nil)
		assert.Equal(t, 204, code)
	})

	t.Run("suspender: sin sesión, sin WebSocket, sin búsqueda y recalcula avales", func(t *testing.T) {
		carlos := e.CreateUnlockedRider("Carlos", tepic)
		e.CreateListing(carlos, "Pieza de Carlos", 5000)
		eli := e.CreateRider("Eli", tepic)
		_, _ = carlos.JSON("POST", "/users/"+eli.ID.String()+"/endorsement", nil)
		require.NoError(t, e.DB.Exec(`UPDATE settings SET min_endorsements = 1`).Error)
		e.Cache.Delete(context.Background(), "settings")
		// Eli llega a 1 aval válido.
		_, _ = ana.JSON("POST", "/users/"+eli.ID.String()+"/endorsement", nil)
		_, info := eli.JSON("GET", "/me/unlock-status", nil)
		require.Equal(t, "endorsements", info["unlockStatus"])

		ws := carlos.WS()
		code, _ := admin.JSON("POST", "/admin/users/"+carlos.ID.String()+"/suspend", nil)
		require.Equal(t, 204, code)

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		var ev map[string]any
		err := wsjson.Read(ctx, ws.conn, &ev)
		assert.Equal(t, websocket.StatusCode(4001), websocket.CloseStatus(err), "el socket se cierra con el código 4001")

		code, _ = carlos.JSON("GET", "/auth/me", nil)
		assert.Equal(t, 401, code)
		code, m := e.NewClient().JSON("POST", "/auth/login", map[string]any{"email": "carlos@test.mx", "password": "clave-segura-1"})
		assert.Equal(t, 403, code)
		assert.Equal(t, "ACCOUNT_SUSPENDED", ErrCode(m))
		assert.Empty(t, titles(visitor.Search([]int{tepic}, "carlos")))

		// Ana avaló a Eli y sigue activa: Eli conserva su desbloqueo con 1 aval válido (el de Ana).
		_, info = eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "endorsements", info["unlockStatus"])
		code, _ = admin.JSON("POST", "/admin/users/"+ana.ID.String()+"/suspend", nil)
		require.Equal(t, 204, code)
		_, info = eli.JSON("GET", "/me/unlock-status", nil)
		assert.Equal(t, "locked", info["unlockStatus"], "sin avales válidos vuelve a bloquearse")

		code, _ = admin.JSON("POST", "/admin/users/"+carlos.ID.String()+"/reactivate", nil)
		assert.Equal(t, 204, code)
		code, _ = e.NewClient().JSON("POST", "/auth/login", map[string]any{"email": "carlos@test.mx", "password": "clave-segura-1"})
		assert.Equal(t, 200, code)
	})

	t.Run("ficha de usuario con teléfono, historial y conversaciones", func(t *testing.T) {
		dani := e.CreateUnlockedRider("Dani", tepic)
		id := e.CreateListing(dani, "Llanta 29", 80000)
		gus := e.CreateRider("Gus", tepic)
		_, c := gus.JSON("POST", "/listings/"+id+"/conversations", nil)
		gus.JSON("POST", "/conversations/"+c["id"].(string)+"/messages", map[string]string{"body": "Hola, ¿sigue en venta?"})
		dani.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": gus.ID})

		code, d := admin.JSON("GET", "/admin/users/"+dani.ID.String(), nil)
		require.Equal(t, 200, code)
		assert.Equal(t, "3111234567", d["user"].(map[string]any)["profile"].(map[string]any)["phone"])
		assert.Len(t, d["listings"], 1)
		assert.Len(t, d["sales"], 1)
		_, gd := admin.JSON("GET", "/admin/users/"+gus.ID.String(), nil)
		assert.Len(t, gd["purchases"], 1)
		code, convs := admin.List("/admin/users/" + dani.ID.String() + "/conversations")
		require.Equal(t, 200, code)
		require.Len(t, convs, 1)
		assert.EqualValues(t, 1, convs[0]["messagesCount"])

		code, _ = dani.JSON("GET", "/admin/users/"+gus.ID.String(), nil)
		assert.Equal(t, 403, code)
		code, found := admin.JSON("GET", "/admin/users?q=dani", nil)
		require.Equal(t, 200, code)
		assert.EqualValues(t, 1, found["total"])
	})

	t.Run("aprobar tiendas y métricas de éxito", func(t *testing.T) {
		shop := e.CreateShop("Bici Nayarit", tepic)
		code, _ := admin.JSON("POST", "/admin/shops/"+shop.ID.String()+"/approve", nil)
		require.Equal(t, 204, code)
		_, me := shop.JSON("GET", "/auth/me", nil)
		assert.Equal(t, "active", me["status"])

		fran := e.CreateUnlockedRider("Fran", tepic)
		id := e.CreateListing(fran, "Cassette", 20000)
		shop.JSON("POST", "/listings/"+id+"/conversations", nil)
		fran.JSON("POST", "/listings/"+id+"/sell", map[string]any{"buyerId": shop.ID})
		fran.JSON("POST", "/listings/"+id+"/ratings", map[string]any{"stars": 5})
		_, rep := e.CreateRider("Hugo", tepic).JSON("POST", "/reports", map[string]any{"targetType": "user", "targetId": fran.ID, "reason": "Me quiso cobrar de más fuera de la app"})
		_ = rep
		_, list := admin.List("/admin/reports?status=open")
		var userRep string
		for _, r := range list {
			if r["targetType"] == "user" {
				userRep = r["id"].(string)
			}
		}
		require.NotEmpty(t, userRep)
		admin.JSON("POST", "/admin/reports/"+userRep+"/resolve", map[string]string{"resolution": "confirmed_fraud"})

		code, m := admin.JSON("GET", "/admin/metrics", nil)
		require.Equal(t, 200, code)
		assert.EqualValues(t, 2, m["soldCount"], "las ventas de Dani y de Fran")
		assert.EqualValues(t, 1, m["soldWithRatingCount"], "solo la de Fran está calificada")
		assert.EqualValues(t, 1, m["ratedSalesWithConfirmedFraud"])
		assert.EqualValues(t, 100, m["ratedSalesFraudPct"])
		assert.GreaterOrEqual(t, m["ratedSalesWithConfirmedFraud"].(float64), 1.0)
		assert.Greater(t, m["ratedSalesFraudPct"].(float64), 0.0)
		assert.GreaterOrEqual(t, m["confirmedFraudReports"].(float64), 2.0)
	})

	t.Run("la configuración aplica de inmediato", func(t *testing.T) {
		code, m := admin.JSON("PUT", "/admin/settings", map[string]any{
			"minEndorsements": 4, "listingPromoPriceCents": 12900, "shopPromoMonthlyPriceCents": 35000, "paymentInstructions": "Deposita a la cuenta 1234 y envía tu comprobante.",
		})
		require.Equal(t, 200, code, m)
		_, pi := beto.JSON("GET", "/payment-info", nil)
		assert.EqualValues(t, 12900, pi["listingPromoPriceCents"])
		code, m = admin.JSON("PUT", "/admin/settings", map[string]any{"minEndorsements": 0, "paymentInstructions": "x"})
		assert.Equal(t, 400, code)
		_, info := beto.JSON("GET", "/me/unlock-status", nil)
		assert.EqualValues(t, 4, info["minEndorsements"])
	})
}
