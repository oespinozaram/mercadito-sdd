// Package mail envía correo por SMTP genérico. Solo se usa para recuperar la contraseña.
package mail

import (
	"context"
	"log/slog"

	gomail "github.com/wneessen/go-mail"
)

// Sender es lo que necesitan otros paquetes para enviar correo (permite capturarlo en pruebas).
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

type Mailer struct {
	Host, User, Pass, From string
	Port                   int
}

// Send envía un correo de texto plano. Sin SMTP configurado, solo lo registra (desarrollo).
func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if m.Host == "" {
		slog.Warn("SMTP no configurado; el correo no se envió", "asunto", subject)
		return nil
	}
	msg := gomail.NewMsg()
	if err := msg.From(m.From); err != nil {
		return err
	}
	if err := msg.To(to); err != nil {
		return err
	}
	msg.Subject(subject)
	msg.SetBodyString(gomail.TypeTextPlain, body)

	opts := []gomail.Option{gomail.WithPort(m.Port), gomail.WithTLSPolicy(gomail.TLSOpportunistic)}
	if m.User != "" {
		opts = append(opts, gomail.WithSMTPAuth(gomail.SMTPAuthAutoDiscover), gomail.WithUsername(m.User), gomail.WithPassword(m.Pass))
	}
	cl, err := gomail.NewClient(m.Host, opts...)
	if err != nil {
		return err
	}
	return cl.DialAndSendWithContext(ctx, msg)
}
