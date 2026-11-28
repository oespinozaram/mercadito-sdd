package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const resetTTL = 60 * time.Minute

// ForgotPassword envía el enlace de restablecimiento. Siempre termina sin error visible,
// exista o no el correo, para no revelar qué cuentas existen (FR-005).
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	email = normalizeEmail(email)
	if email == "" {
		return nil
	}
	// Límite por correo (rl:reset:{correo}, data-model.md Contador.Clave): silencioso (FR-020).
	if s.Cache.Hit(ctx, "rl:reset:"+email, s.ResetEmailPerHour, time.Hour) {
		return nil
	}
	var u struct {
		ID     uuid.UUID
		Status string
	}
	res := s.DB.WithContext(ctx).Raw(`SELECT id, status::text AS status FROM users WHERE email = ?`, email).Scan(&u)
	if res.Error != nil || res.RowsAffected == 0 || u.Status == "suspended" {
		return nil
	}
	token, hash, err := httpx.NewToken()
	if err != nil {
		return err
	}
	exp := s.Clock.Now().Add(resetTTL)
	if err := s.DB.WithContext(ctx).Exec(`INSERT INTO password_reset_tokens (user_id, token_hash, expires_at) VALUES (?, ?, ?)`, u.ID, hash, exp).Error; err != nil {
		return err
	}
	body := fmt.Sprintf("Hola,\n\nRecibimos una solicitud para restablecer tu contraseña de Mercadito Biker.\n\n"+
		"Abre este enlace para elegir una nueva (vale por 60 minutos y solo se puede usar una vez):\n%s/restablecer?token=%s\n\n"+
		"Si no fuiste tú, ignora este correo.\n", s.AppURL, token)
	return s.Mailer.Send(ctx, email, "Restablece tu contraseña de Mercadito Biker", body)
}

// ResetPassword cambia la contraseña con un token válido, de un solo uso, y cierra todas las sesiones.
func (s *Service) ResetPassword(ctx context.Context, token, newPassword string) error {
	if err := checkPassword(newPassword); err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), BcryptCost)
	if err != nil {
		return err
	}
	now := s.Clock.Now()
	var userID uuid.UUID
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row struct{ UserID uuid.UUID }
		res := tx.Raw(`UPDATE password_reset_tokens SET used_at = ?, updated_at = now()
			WHERE token_hash = ? AND used_at IS NULL AND expires_at > ? RETURNING user_id`,
			now, httpx.HashToken(token), now).Scan(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return httpx.Err("TOKEN_INVALID_OR_EXPIRED")
		}
		userID = row.UserID
		if err := tx.Exec(`UPDATE users SET password_hash = ?, updated_at = now() WHERE id = ?`, string(hash), userID).Error; err != nil {
			return err
		}
		return tx.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID).Error
	})
	return err
}
