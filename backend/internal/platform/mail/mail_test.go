package mail

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Sin Gmail no se envía nada; qué se registra depende del entorno (FR-007, Principio V).
func TestMailerWithoutGmailLogsByEnv(t *testing.T) {
	const body = "Abre este enlace: http://localhost/restablecer?token=SECRETO"

	t.Run("development registra asunto y cuerpo", func(t *testing.T) {
		buf := captureLog(t)
		m := &Mailer{Env: "development"}
		require.NoError(t, m.Send(context.Background(), "ana@test.mx", "Restablece tu contraseña", body))
		assert.Contains(t, buf.String(), "Restablece")
		assert.Contains(t, buf.String(), "token=SECRETO")
	})

	t.Run("otro entorno registra solo el asunto, nunca el enlace", func(t *testing.T) {
		buf := captureLog(t)
		m := &Mailer{Env: "staging"}
		require.NoError(t, m.Send(context.Background(), "ana@test.mx", "Restablece tu contraseña", body))
		assert.Contains(t, buf.String(), "Restablece")
		assert.NotContains(t, buf.String(), "SECRETO")
		assert.NotContains(t, buf.String(), "ana@test.mx")
	})
}
