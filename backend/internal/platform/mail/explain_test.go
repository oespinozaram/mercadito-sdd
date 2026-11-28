package mail

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestExplain(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"credenciales", errors.New("535 5.7.8 Username and Password not accepted"), "Gmail rechazó las credenciales"},
		{"cuota", errors.New("550 5.4.5 Daily user sending limit exceeded"), "cuota diaria"},
		{"tiempo agotado", fmt.Errorf("dial: %w", context.DeadlineExceeded), "No se pudo conectar con Gmail"},
		{"otro", errors.New("554 5.7.0 Message rejected"), "Gmail rechazó el envío (554)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Contains(t, Explain(tc.err), tc.want)
		})
	}
}

func TestExplainNeverLeaksPassword(t *testing.T) {
	secret := "abcdefghijklmnop"
	err := fmt.Errorf("auth failed for mb@gmail.com:%s: 535 5.7.8 bad", secret)
	assert.NotContains(t, Explain(err), secret)
	assert.NotContains(t, Explain(errors.New("weird "+secret)), secret)
}
