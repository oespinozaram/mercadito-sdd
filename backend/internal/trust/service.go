// Package trust: avales y estado de desbloqueo para publicar (FR-009 a FR-013).
package trust

import (
	"context"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/settings"
	"gorm.io/gorm"
)

type Service struct {
	DB       *gorm.DB
	Cache    *cache.Cache
	Settings *settings.Service
}

// Info es lo que ve el ciclista sobre su propio desbloqueo (FR-013).
type Info struct {
	UnlockStatus     string `json:"unlockStatus"`
	EndorsementCount int    `json:"endorsementCount"`
	MinEndorsements  int    `json:"minEndorsements"`
	Missing          int    `json:"missing"`
}

// NextStatus aplica las transiciones por avales (data-model.md › Desbloqueo).
// Los estados `admin` y `revoked` no cambian por avales.
func NextStatus(current string, count, min int) string {
	switch {
	case current == "locked" && count >= min:
		return "endorsements"
	case current == "endorsements" && count < min:
		return "locked"
	}
	return current
}

// ValidCount cuenta avales de avaladores activos y desbloqueados.
func (s *Service) ValidCount(ctx context.Context, id uuid.UUID) (int, error) {
	var n int
	err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM endorsements e JOIN users u ON u.id = e.endorser_id
		WHERE e.endorsee_id = ? AND u.status = 'active' AND u.unlock_status IN ('endorsements','admin')`, id).Scan(&n).Error
	return n, err
}

func (s *Service) Info(ctx context.Context, id uuid.UUID) (*Info, error) {
	var st string
	if err := s.DB.WithContext(ctx).Raw(`SELECT unlock_status::text FROM users WHERE id = ?`, id).Scan(&st).Error; err != nil {
		return nil, err
	}
	n, err := s.ValidCount(ctx, id)
	if err != nil {
		return nil, err
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	min := int(cfg.MinEndorsements)
	missing := 0
	if st != "endorsements" && st != "admin" && n < min {
		missing = min - n
	}
	return &Info{UnlockStatus: st, EndorsementCount: n, MinEndorsements: min, Missing: missing}, nil
}

// Recalculate aplica NextStatus con el mínimo vigente a un ciclista.
func (s *Service) Recalculate(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	var st string
	if err := tx.Raw(`SELECT unlock_status::text FROM users WHERE id = ? AND role = 'rider'`, id).Scan(&st).Error; err != nil || st == "" {
		return err
	}
	n, err := s.ValidCount(ctx, id)
	if err != nil {
		return err
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return err
	}
	next := NextStatus(st, n, int(cfg.MinEndorsements))
	if next == st {
		return nil
	}
	if err := tx.Exec(`UPDATE users SET unlock_status = ?, updated_at = now() WHERE id = ?`, next, id).Error; err != nil {
		return err
	}
	// Si cambió su desbloqueo, el valor de los avales que dio también cambia.
	return s.RecalculateEndorsees(ctx, id)
}

// RecalculateEndorsees recalcula a quienes recibieron avales de este usuario (al suspenderlo o bloquearlo).
func (s *Service) RecalculateEndorsees(ctx context.Context, endorserID uuid.UUID) error {
	var rows []struct{ EndorseeID uuid.UUID }
	if err := s.DB.WithContext(ctx).Raw(`SELECT endorsee_id FROM endorsements WHERE endorser_id = ?`, endorserID).Scan(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		id := r.EndorseeID
		if err := s.Recalculate(ctx, s.DB.WithContext(ctx), id); err != nil {
			return err
		}
		s.Cache.Delete(ctx, "profile:"+id.String())
	}
	return nil
}

// AdminSetUnlock: grant → admin, revoke → revoked, reset → vuelve a la regla de avales (FR-012).
func (s *Service) AdminSetUnlock(ctx context.Context, id uuid.UUID, action string) error {
	var role string
	if err := s.DB.WithContext(ctx).Raw(`SELECT role::text FROM users WHERE id = ?`, id).Scan(&role).Error; err != nil {
		return err
	}
	if role != "rider" {
		return httpx.Err("NOT_FOUND")
	}
	switch action {
	case "grant":
		if err := s.DB.WithContext(ctx).Exec(`UPDATE users SET unlock_status='admin', updated_at=now() WHERE id=?`, id).Error; err != nil {
			return err
		}
	case "revoke":
		if err := s.DB.WithContext(ctx).Exec(`UPDATE users SET unlock_status='revoked', updated_at=now() WHERE id=?`, id).Error; err != nil {
			return err
		}
	case "reset":
		if err := s.DB.WithContext(ctx).Exec(`UPDATE users SET unlock_status='locked', updated_at=now() WHERE id=?`, id).Error; err != nil {
			return err
		}
		if err := s.Recalculate(ctx, s.DB.WithContext(ctx), id); err != nil {
			return err
		}
	default:
		return httpx.InvalidField("action", "La acción debe ser grant, revoke o reset.")
	}
	s.Cache.Delete(ctx, "profile:"+id.String())
	// Un cambio de desbloqueo puede cambiar el valor de los avales que ese usuario dio.
	return s.RecalculateEndorsees(ctx, id)
}
