package textnorm

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestWords(t *testing.T) {
	assert.Equal(t, []string{"cadena", "balero"}, Words("Cádena  BALERO"))
	assert.Equal(t, []string{"llanta", "29"}, Words("Llanta, 29 llanta"))
	assert.Empty(t, Words("   "))
}

func TestFold(t *testing.T) {
	assert.Equal(t, "bicicleta ninos", Fold("Bicicleta NIÑOS"))
	assert.Equal(t, "ajuste de cadena", Fold("Ajuste de Cádena"))
}
