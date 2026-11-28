package mail

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeSender bloquea durante delay y avisa cuando terminó.
type fakeSender struct {
	delay time.Duration
	err   error
	done  chan error // recibe el error del contexto con que se llamó
}

func (f *fakeSender) Send(ctx context.Context, _, _, _ string) error {
	time.Sleep(f.delay)
	f.done <- ctx.Err()
	return f.err
}

// syncBuffer es un búfer seguro para el registro de la goroutine en segundo plano.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	buf := &syncBuffer{}
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return buf
}

func TestBackgroundReturnsImmediately(t *testing.T) {
	f := &fakeSender{delay: 2 * time.Second, done: make(chan error, 1)}
	b := &Background{Next: f, Timeout: 5 * time.Second}

	start := time.Now()
	require.NoError(t, b.Send(context.Background(), "a@b.mx", "Asunto", "Cuerpo"))
	assert.Less(t, time.Since(start), 50*time.Millisecond)
	select {
	case <-f.done:
	case <-time.After(4 * time.Second):
		t.Fatal("el envío en segundo plano no se ejecutó")
	}
}

func TestBackgroundSurvivesRequestCancel(t *testing.T) {
	f := &fakeSender{delay: 100 * time.Millisecond, done: make(chan error, 1)}
	b := &Background{Next: f, Timeout: 5 * time.Second}

	ctx, cancel := context.WithCancel(context.Background())
	require.NoError(t, b.Send(ctx, "a@b.mx", "Asunto", "Cuerpo"))
	cancel() // la petición HTTP terminó
	assert.NoError(t, <-f.done, "el contexto del envío no debe cancelarse con el de la petición")
}

func TestBackgroundLogsFailure(t *testing.T) {
	buf := captureLog(t)
	f := &fakeSender{err: errors.New("535 5.7.8 Username and Password not accepted"), done: make(chan error, 1)}
	b := &Background{Next: f, Timeout: time.Second}

	require.NoError(t, b.Send(context.Background(), "persona@ejemplo.mx", "Restablece", "enlace secreto"))
	<-f.done
	assert.Eventually(t, func() bool { return bytes.Contains([]byte(buf.String()), []byte("credenciales")) },
		time.Second, 10*time.Millisecond)
	log := buf.String()
	assert.Contains(t, log, "no se pudo enviar el correo")
	assert.NotContains(t, log, "persona@ejemplo.mx", "no se registra el destinatario")
	assert.NotContains(t, log, "enlace secreto", "no se registra el cuerpo")
}
