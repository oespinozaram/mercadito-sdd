package auth

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	pmail "github.com/mercadito-biker/backend/internal/platform/mail"
	"gorm.io/gorm"
)

const (
	verificationTTL = 24 * time.Hour
	// verifyDayKey cuenta los correos de verificación de toda la app, para no agotar la cuota de
	// Gmail que también usa la recuperación de contraseña (spec 003, FR-022).
	verifyDayKey    = "rl:verify-day"
	verifyDayWindow = 24 * time.Hour
)

func warnVerifyDayReached() {
	slog.Warn("se alcanzó el tope diario de correos de verificación (RATE_LIMIT_VERIFY_EMAILS_PER_DAY); no se enviarán más hasta que termine la ventana de 24 horas")
}

// issueVerification crea el enlace de verificación de la cuenta. Solo hay uno por usuario: el nuevo
// reemplaza al anterior (spec 003, FR-007).
func (s *Service) issueVerification(tx *gorm.DB, userID uuid.UUID) (string, error) {
	token, hash, err := httpx.NewToken()
	if err != nil {
		return "", err
	}
	err = tx.Exec(`INSERT INTO email_verifications (user_id, token_hash, expires_at) VALUES (?, ?, ?)
		ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at, updated_at = now()`,
		userID, hash, s.Clock.Now().Add(verificationTTL)).Error
	return token, err
}

// sendVerification envía el enlace. Un fallo de envío no afecta a la cuenta: se registra el motivo,
// sin destinatario ni enlace, y la persona puede pedir otro (FR-011).
func (s *Service) sendVerification(ctx context.Context, email, token string) {
	body := fmt.Sprintf("Hola,\n\nGracias por crear tu cuenta en Mercadito Biker. Para usar la app completa, verifica tu correo.\n\n"+
		"Abre este enlace y pulsa \"Verificar mi correo\" (vale por 24 horas):\n%s/verificar?token=%s\n\n"+
		"Si no fuiste tú quien creó la cuenta, ignora este correo.\n", s.AppURL, token)
	if err := s.Mailer.Send(ctx, email, "Verifica tu correo de Mercadito Biker", body); err != nil {
		slog.Error("no se pudo enviar el correo de verificación", "motivo", pmail.Explain(err))
	}
}

// sendFirstVerification envía el correo del registro, salvo que se haya alcanzado el tope diario: la
// cuenta se crea igual y la persona podrá pedir el reenvío (FR-022).
func (s *Service) sendFirstVerification(ctx context.Context, email, token string) {
	if s.Cache.Hit(ctx, verifyDayKey, s.VerifyEmailsPerDay, verifyDayWindow) {
		warnVerifyDayReached()
		return
	}
	s.sendVerification(ctx, email, token)
}

// ResendVerification envía un enlace nuevo, que reemplaza al anterior (FR-010). Los límites se
// evalúan antes, en el handler.
func (s *Service) ResendVerification(ctx context.Context, userID uuid.UUID) error {
	var u struct {
		Email    string
		Verified bool
	}
	res := s.DB.WithContext(ctx).Raw(`SELECT email::text AS email, email_verified_at IS NOT NULL AS verified FROM users WHERE id = ?`, userID).Scan(&u)
	if res.Error != nil || res.RowsAffected == 0 || u.Verified {
		return res.Error
	}
	token, err := s.issueVerification(s.DB.WithContext(ctx), userID)
	if err != nil {
		return err
	}
	s.sendVerification(ctx, u.Email, token)
	return nil
}

// ConfirmEmail verifica la cuenta dueña del enlace (FR-008, FR-009; data-model.md §4).
func (s *Service) ConfirmEmail(ctx context.Context, token string) (alreadyVerified bool, err error) {
	now := s.Clock.Now()
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			UserID    uuid.UUID
			ExpiresAt time.Time
			Verified  bool
		}
		res := tx.Raw(`SELECT v.user_id, v.expires_at, u.email_verified_at IS NOT NULL AS verified
			FROM email_verifications v JOIN users u ON u.id = v.user_id
			WHERE v.token_hash = ? FOR UPDATE`, httpx.HashToken(token)).Scan(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return httpx.Err("VERIFICATION_LINK_INVALID")
		}
		if row.Verified {
			alreadyVerified = true
			return nil
		}
		if !row.ExpiresAt.After(now) {
			return httpx.Err("VERIFICATION_LINK_INVALID")
		}
		return tx.Exec(`UPDATE users SET email_verified_at = ?, updated_at = now() WHERE id = ?`, now, row.UserID).Error
	})
	return alreadyVerified, err
}
