package mail

import (
	"context"
	"errors"
	"net"
	"regexp"
	"strings"
)

var smtpCode = regexp.MustCompile(`\b([45]\d\d)\b`)

// Explain traduce un error de envío a un motivo legible en español para quien opera la app
// (FR-005, research.md §5). Nunca devuelve el texto crudo del error, que podría traer datos de la
// conexión; solo el motivo y, si lo hay, el código SMTP.
func Explain(err error) string {
	if err == nil {
		return ""
	}
	var ne net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()) {
		return "No se pudo conectar con Gmail (red o tiempo de espera)"
	}
	msg := strings.ToLower(err.Error())
	switch {
	case strings.Contains(msg, "535") || strings.Contains(msg, "5.7.8"):
		return "Gmail rechazó las credenciales: revisa GMAIL_ADDRESS y GMAIL_APP_PASSWORD (¿se revocó la contraseña de aplicación?)"
	case strings.Contains(msg, "5.4.5") || (strings.Contains(msg, "550") && strings.Contains(msg, "limit")):
		return "Gmail rechazó el envío por cuota diaria de la cuenta"
	case strings.Contains(msg, "dial") || strings.Contains(msg, "connection refused") || strings.Contains(msg, "no such host"):
		return "No se pudo conectar con Gmail (red o tiempo de espera)"
	}
	if m := smtpCode.FindStringSubmatch(msg); m != nil {
		return "Gmail rechazó el envío (" + m[1] + ")"
	}
	return "Gmail rechazó el envío"
}
