package integration

import (
	"fmt"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func (c *Client) Search(zones []int, q string) map[string]any {
	c.T.Helper()
	zs := ""
	for i, z := range zones {
		if i > 0 {
			zs += ","
		}
		zs += fmt.Sprint(z)
	}
	code, m := c.JSON("GET", "/listings?zones="+zs+"&q="+url.QueryEscape(q), nil)
	require.Equal(c.T, 200, code, m)
	return m
}

func titles(m map[string]any) []string { return ids(m["items"].([]any)) }

func TestUS2_Busqueda(t *testing.T) {
	e := NewEnv(t)
	tepic, xalisco, compostela := e.CreateZone("Tepic"), e.CreateZone("Xalisco"), e.CreateZone("Compostela")
	e.MakeNeighbors(tepic, xalisco)
	ana := e.CreateUnlockedRider("Ana", tepic)
	beto := e.CreateUnlockedRider("Beto", xalisco)
	caro := e.CreateUnlockedRider("Caro", compostela)

	cadena := e.CreateListing(ana, "Cadena Shimano 11v", 45000)
	e.Advance(time.Minute)
	llanta := e.CreateListing(beto, "Llanta 29 Maxxis", 80000)
	e.Advance(time.Minute)
	e.CreateListing(caro, "Manubrio carbono", 120000)
	visitor := e.NewClient()

	t.Run("sin zonas pide elegir al menos una", func(t *testing.T) {
		code, m := visitor.JSON("GET", "/listings?q=cadena", nil)
		assert.Equal(t, 400, code)
		assert.Equal(t, "VALIDATION", ErrCode(m))
	})

	t.Run("filtra por zona, sin sesión", func(t *testing.T) {
		assert.ElementsMatch(t, []string{"Cadena Shimano 11v", "Llanta 29 Maxxis"}, titles(visitor.Search([]int{tepic, xalisco}, "")))
		assert.Equal(t, []string{"Manubrio carbono"}, titles(visitor.Search([]int{compostela}, "")))
		assert.Empty(t, titles(visitor.Search([]int{tepic}, "manubrio")))
	})

	t.Run("no distingue mayúsculas ni acentos y exige todas las palabras", func(t *testing.T) {
		z := []int{tepic, xalisco}
		assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(visitor.Search(z, "CADENA")))
		assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(visitor.Search(z, "cádena")))
		assert.Equal(t, []string{"Cadena Shimano 11v"}, titles(visitor.Search(z, "shimano cadena")))
		assert.Empty(t, titles(visitor.Search(z, "cadena llanta")))
	})

	t.Run("sin coincidencias no hay sugerencias ni promociones", func(t *testing.T) {
		m := visitor.Search([]int{tepic, xalisco}, "manubrio")
		assert.Empty(t, m["items"])
		assert.EqualValues(t, 0, m["total"])
		assert.Empty(t, m["shopPromotions"])
	})

	t.Run("orden: más reciente primero", func(t *testing.T) {
		assert.Equal(t, []string{"Llanta 29 Maxxis", "Cadena Shimano 11v"}, titles(visitor.Search([]int{tepic, xalisco}, "")))
	})

	t.Run("una promoción vigente va primero y vence a los 30 días", func(t *testing.T) {
		require.NoError(t, e.DB.Exec(`INSERT INTO listing_promotions (listing_id, price_cents, status, activated_at, ends_at)
			VALUES (?, 9900, 'active', ?, ?)`, cadena, e.Clock.Now(), e.Clock.Now().Add(30*24*time.Hour)).Error)
		e.BumpSearch()
		m := visitor.Search([]int{tepic, xalisco}, "")
		assert.Equal(t, []string{"Cadena Shimano 11v", "Llanta 29 Maxxis"}, titles(m))
		assert.Equal(t, true, m["items"].([]any)[0].(map[string]any)["isPromoted"])
		assert.Equal(t, false, m["items"].([]any)[1].(map[string]any)["isPromoted"])

		e.Advance(31 * 24 * time.Hour)
		e.BumpSearch()        // equivale a que venza el TTL de 60 s de la caché
		e.Relogin(ana, "Ana") // las sesiones duran 30 días: la de Ana también venció
		m = visitor.Search([]int{tepic, xalisco}, "")
		assert.Equal(t, false, m["items"].([]any)[0].(map[string]any)["isPromoted"])
	})

	t.Run("apartadas, vendidas, cerradas, ocultas y de cuentas suspendidas no aparecen", func(t *testing.T) {
		e.CreateListing(ana, "Pedal plataforma", 20000)
		z := []int{tepic}
		assert.Contains(t, titles(visitor.Search(z, "pedal")), "Pedal plataforma")

		for _, set := range []string{`status='reserved'`, `status='closed'`, `moderation_hidden=true`} {
			require.NoError(t, e.DB.Exec(`UPDATE listings SET `+set+` WHERE title='Pedal plataforma'`).Error)
			e.BumpSearch()
			assert.Empty(t, titles(visitor.Search(z, "pedal")), set)
			require.NoError(t, e.DB.Exec(`UPDATE listings SET status='active', moderation_hidden=false WHERE title='Pedal plataforma'`).Error)
		}
		e.BumpSearch()
		require.NoError(t, e.DB.Exec(`UPDATE users SET status='suspended' WHERE id=?`, ana.ID).Error)
		e.BumpSearch()
		assert.Empty(t, titles(visitor.Search(z, "pedal")))
		require.NoError(t, e.DB.Exec(`UPDATE users SET status='active' WHERE id=?`, ana.ID).Error)
		e.BumpSearch()
	})

	t.Run("una publicación nueva aparece en la siguiente búsqueda (caché versionada)", func(t *testing.T) {
		assert.Empty(t, titles(visitor.Search([]int{tepic}, "sillin")))
		e.CreateListing(ana, "Sillín ergonómico", 30000)
		assert.Equal(t, []string{"Sillín ergonómico"}, titles(visitor.Search([]int{tepic}, "sillin")))
	})

	t.Run("detalle: apartada no permite iniciar chat", func(t *testing.T) {
		buyer := e.CreateRider("Gus", tepic)
		_, d := buyer.JSON("GET", "/listings/"+llanta, nil)
		assert.Equal(t, true, d["viewer"].(map[string]any)["canStartChat"])
		require.NoError(t, e.DB.Exec(`UPDATE listings SET status='reserved' WHERE id=?`, llanta).Error)
		_, d = buyer.JSON("GET", "/listings/"+llanta, nil)
		assert.Equal(t, false, d["viewer"].(map[string]any)["canStartChat"])
		_, d = visitor.JSON("GET", "/listings/"+llanta, nil)
		assert.Equal(t, false, d["viewer"].(map[string]any)["canStartChat"])
	})
}
