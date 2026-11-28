package trust

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNextStatus(t *testing.T) {
	cases := []struct {
		name       string
		cur        string
		count, min int
		want       string
	}{
		{"llega al mínimo", "locked", 3, 3, "endorsements"},
		{"aún no llega", "locked", 2, 3, "locked"},
		{"baja del mínimo", "endorsements", 2, 3, "locked"},
		{"se mantiene en el mínimo", "endorsements", 3, 3, "endorsements"},
		{"admin no cambia por avales", "admin", 0, 3, "admin"},
		{"revocado ignora los avales", "revoked", 10, 3, "revoked"},
		{"subir el mínimo no afecta si ya cumple", "endorsements", 5, 3, "endorsements"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			assert.Equal(t, c.want, NextStatus(c.cur, c.count, c.min))
		})
	}
}
