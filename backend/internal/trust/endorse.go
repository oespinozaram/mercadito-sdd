package trust

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"gorm.io/gorm"
)

type Viewer struct {
	EndorsedByMe bool   `json:"endorsedByMe"`
	CanEndorse   bool   `json:"canEndorse"`
	Reason       string `json:"reason,omitempty"`
}

func (s *Service) targetIsRider(ctx context.Context, id uuid.UUID) (bool, error) {
	var row struct{ Role string }
	res := s.DB.WithContext(ctx).Raw(`SELECT role::text AS role FROM users WHERE id = ? AND status = 'active'`, id).Scan(&row)
	if res.Error != nil {
		return false, res.Error
	}
	if res.RowsAffected == 0 {
		return false, httpx.Err("NOT_FOUND")
	}
	return row.Role == "rider", nil
}

// Endorse registra un aval "yo lo conozco" (FR-010). Quien avala debe estar desbloqueado.
func (s *Service) Endorse(ctx context.Context, p *httpx.Principal, target uuid.UUID) (int, error) {
	if p.Role != "rider" || !p.IsUnlocked() {
		return 0, httpx.Err("NOT_UNLOCKED")
	}
	if target == p.ID {
		return 0, httpx.Err("CANNOT_ENDORSE_SELF")
	}
	isRider, err := s.targetIsRider(ctx, target)
	if err != nil {
		return 0, err
	}
	if !isRider {
		return 0, httpx.Err("TARGET_NOT_RIDER")
	}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&Endorsement{EndorserID: p.ID, EndorseeID: target}).Error; err != nil {
			if errors.Is(err, gorm.ErrDuplicatedKey) {
				return httpx.Err("ALREADY_ENDORSED")
			}
			return err
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	if err := s.afterChange(ctx, target); err != nil {
		return 0, err
	}
	return s.ValidCount(ctx, target)
}

// Withdraw retira el aval propio (FR-011).
func (s *Service) Withdraw(ctx context.Context, p *httpx.Principal, target uuid.UUID) error {
	if err := s.DB.WithContext(ctx).Where("endorser_id = ? AND endorsee_id = ?", p.ID, target).Delete(&Endorsement{}).Error; err != nil {
		return err
	}
	return s.afterChange(ctx, target)
}

func (s *Service) afterChange(ctx context.Context, target uuid.UUID) error {
	if err := s.Recalculate(ctx, s.DB.WithContext(ctx), target); err != nil {
		return err
	}
	s.Cache.Delete(ctx, "profile:"+target.String())
	return nil
}

// ViewerState dice si quien mira ya avaló y si puede hacerlo (sin caché: depende de la sesión).
func (s *Service) ViewerState(ctx context.Context, p *httpx.Principal, target uuid.UUID) (*Viewer, error) {
	isRider, err := s.targetIsRider(ctx, target)
	if err != nil {
		return nil, err
	}
	var n int64
	s.DB.WithContext(ctx).Model(&Endorsement{}).Where("endorser_id = ? AND endorsee_id = ?", p.ID, target).Count(&n)
	v := &Viewer{EndorsedByMe: n > 0}
	switch {
	case target == p.ID:
		v.Reason = "CANNOT_ENDORSE_SELF"
	case !isRider:
		v.Reason = "TARGET_NOT_RIDER"
	case p.Role != "rider" || !p.IsUnlocked():
		v.Reason = "NOT_UNLOCKED"
	default:
		v.CanEndorse = !v.EndorsedByMe
	}
	return v, nil
}

func targetID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) endorse(c *gin.Context) {
	id, ok := targetID(c)
	if !ok {
		return
	}
	n, err := h.Svc.Endorse(c.Request.Context(), httpx.Current(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{"endorsementCount": n})
}

func (h *Handler) withdraw(c *gin.Context) {
	id, ok := targetID(c)
	if !ok {
		return
	}
	if err := h.Svc.Withdraw(c.Request.Context(), httpx.Current(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) viewer(c *gin.Context) {
	id, ok := targetID(c)
	if !ok {
		return
	}
	v, err := h.Svc.ViewerState(c.Request.Context(), httpx.Current(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}
