package integration

import (
	"fmt"
	"net/url"
	"sort"
	"testing"
	"time"

	"github.com/mercadito-biker/backend/internal/platform/db"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// SC-003: con 1,000 publicaciones activas la búsqueda responde rápido (objetivo interno: p95 < 300 ms sin caché).
func TestPerf_BusquedaConMilPublicaciones(t *testing.T) {
	e := NewEnv(t)
	require.NoError(t, db.SeedDemo(e.DB, 1000))
	var zones []int
	require.NoError(t, e.DB.Raw(`SELECT id FROM zones WHERE name LIKE 'Demo%' ORDER BY id`).Scan(&zones).Error)
	require.Len(t, zones, 2)

	visitor := e.CreateRider("Vera", zones[0]) // buscar exige cuenta verificada (spec 003)
	terms := []string{"cadena", "llanta shimano", "manubrio sram", "casco", "pedales trek", "cassette", "frenos", "rin 29", "giant", "kmc"}
	var times []time.Duration
	for i := 0; i < 20; i++ {
		// Cada consulta usa un término o página distintos: ninguna sale de la caché.
		path := fmt.Sprintf("/listings?zones=%d,%d&q=%s&page=%d", zones[0], zones[1], url.QueryEscape(terms[i%len(terms)]), 1+i/len(terms))
		start := time.Now()
		code, m := visitor.JSON("GET", path, nil)
		times = append(times, time.Since(start))
		require.Equal(t, 200, code, m)
	}
	sort.Slice(times, func(i, j int) bool { return times[i] < times[j] })
	p95 := times[18]
	t.Logf("p95 sin caché: %s (máximo %s)", p95, times[19])
	assert.Less(t, p95, 300*time.Millisecond)

	// Con caché, la misma búsqueda es aún más rápida.
	start := time.Now()
	visitor.JSON("GET", fmt.Sprintf("/listings?zones=%d,%d&q=cadena", zones[0], zones[1]), nil)
	first := time.Since(start)
	start = time.Now()
	visitor.JSON("GET", fmt.Sprintf("/listings?zones=%d,%d&q=cadena", zones[0], zones[1]), nil)
	t.Logf("sin caché %s, con caché %s", first, time.Since(start))
}
