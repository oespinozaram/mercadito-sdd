// Package mail envía correo por Gmail con contraseña de aplicación. Se usa para recuperar la
// contraseña (spec 002, FR-001 a FR-007) y para verificar el correo de la cuenta (spec 003).
package mail

import (
	"context"
	"log/slog"
	"time"

	gomail "github.com/wneessen/go-mail"
)

// Sender es lo que necesitan otros paquetes para enviar correo (permite capturarlo en pruebas).
type Sender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// Gmail queda fijo: el operador solo configura la cuenta y su contraseña de aplicación (FR-002).
const (
	gmailHost   = "smtp.gmail.com"
	gmailPort   = 587 // STARTTLS
	sendTimeout = 15 * time.Second
)

type Mailer struct {
	Address     string // cuenta de Gmail; vacío = modo registro (nunca en producción)
	AppPassword string // secreto: nunca se registra
	FromName    string
	Env         string // APP_ENV; decide qué se registra sin Gmail (FR-007)
}

// Send envía un correo de texto plano por Gmail. Sin cuenta configurada no envía nada: con
// APP_ENV=development registra asunto y cuerpo para poder probar el flujo; en cualquier otro
// entorno, solo el asunto, nunca el enlace.
func (m *Mailer) Send(ctx context.Context, to, subject, body string) error {
	if m.Address == "" {
		if m.Env == "development" {
			slog.Info("correo no enviado (modo desarrollo)", "asunto", subject, "cuerpo", body)
		} else {
			slog.Info("correo no enviado: Gmail no está configurado", "asunto", subject)
		}
		return nil
	}
	msg := gomail.NewMsg()
	if err := msg.FromFormat(m.FromName, m.Address); err != nil {
		return err
	}
	if err := msg.To(to); err != nil {
		return err
	}
	msg.Subject(subject)
	msg.SetBodyString(gomail.TypeTextPlain, body)

	cl, err := gomail.NewClient(gmailHost,
		gomail.WithPort(gmailPort),
		gomail.WithTLSPolicy(gomail.TLSMandatory),
		gomail.WithSMTPAuth(gomail.SMTPAuthPlain),
		gomail.WithUsername(m.Address),
		gomail.WithPassword(m.AppPassword),
		gomail.WithTimeout(sendTimeout),
	)
	if err != nil {
		return err
	}
	return cl.DialAndSendWithContext(ctx, msg)
}
