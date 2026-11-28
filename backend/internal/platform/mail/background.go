package mail

import (
	"context"
	"log/slog"
	"time"
)

// Background envía el correo en segundo plano: Send regresa de inmediato y la solicitud HTTP no
// espera a Gmail (research.md §4). Así tampoco se nota en el tiempo de respuesta si un correo está
// registrado (Principio V). Un envío en curso se pierde si la app se reinicia en ese momento; la
// persona puede volver a solicitarlo.
type Background struct {
	Next    Sender
	Timeout time.Duration
}

func (b *Background) Send(ctx context.Context, to, subject, body string) error {
	sendCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), b.Timeout)
	go func() {
		defer cancel()
		if err := b.Next.Send(sendCtx, to, subject, body); err != nil {
			// Sin destinatario ni cuerpo: solo el motivo y el asunto.
			slog.Error("no se pudo enviar el correo", "motivo", Explain(err), "asunto", subject)
		}
	}()
	return nil
}
