package listings

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

// transition aplica un cambio de estado permitido por data-model.md › Transiciones › Publicación.
func (s *Service) transition(ctx context.Context, id uuid.UUID, p *httpx.Principal, from []string, to string, buyer *uuid.UUID) (*Detail, error) {
	l, err := s.owned(ctx, id, p)
	if err != nil {
		return nil, err
	}
	allowed := false
	for _, f := range from {
		if l.Status == f {
			allowed = true
		}
	}
	if !allowed {
		return nil, httpx.Err("INVALID_TRANSITION")
	}
	if to == "sold" {
		var n int64
		s.DB.WithContext(ctx).Table("conversations").Where("listing_id = ? AND buyer_id = ?", id, buyer).Count(&n)
		if buyer == nil || n == 0 {
			return nil, httpx.Err("BUYER_NOT_IN_CONVERSATIONS")
		}
	}
	set := map[string]any{"status": to, "updated_at": s.Clock.Now()}
	if to == "sold" || to == "closed" {
		set["closed_at"] = s.Clock.Now()
	}
	if to == "sold" {
		set["buyer_id"] = *buyer
	}
	if err := s.DB.WithContext(ctx).Model(&Listing{}).Where("id = ?", id).Updates(set).Error; err != nil {
		return nil, err
	}
	s.bump(ctx)
	profiles := []uuid.UUID{p.ID}
	if buyer != nil {
		profiles = append(profiles, *buyer)
	}
	s.Users.InvalidateProfile(ctx, profiles...)

	if to == "sold" || to == "closed" {
		var convs []struct {
			ID      uuid.UUID
			BuyerID uuid.UUID
		}
		s.DB.WithContext(ctx).Raw(`SELECT id, buyer_id FROM conversations WHERE listing_id = ?`, id).Scan(&convs)
		for _, cv := range convs {
			ev := map[string]any{"conversationId": cv.ID, "listingStatus": to}
			s.Hub.SendToUser(cv.BuyerID, "conversation.readonly", ev)
			s.Hub.SendToUser(p.ID, "conversation.readonly", ev)
		}
	}
	return s.Get(ctx, id, p)
}

func (s *Service) Reserve(ctx context.Context, id uuid.UUID, p *httpx.Principal) (*Detail, error) {
	return s.transition(ctx, id, p, []string{"active"}, "reserved", nil)
}

func (s *Service) Reactivate(ctx context.Context, id uuid.UUID, p *httpx.Principal) (*Detail, error) {
	return s.transition(ctx, id, p, []string{"reserved"}, "active", nil)
}

func (s *Service) Sell(ctx context.Context, id uuid.UUID, p *httpx.Principal, buyer uuid.UUID) (*Detail, error) {
	return s.transition(ctx, id, p, []string{"active", "reserved"}, "sold", &buyer)
}

func (s *Service) Close(ctx context.Context, id uuid.UUID, p *httpx.Principal) (*Detail, error) {
	return s.transition(ctx, id, p, []string{"active", "reserved"}, "closed", nil)
}

func (h *Handler) lifecycle(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := listingID(c)
		if !ok {
			return
		}
		var d *Detail
		var err error
		ctx, p := c.Request.Context(), httpx.Current(c)
		switch action {
		case "reserve":
			d, err = h.Svc.Reserve(ctx, id, p)
		case "reactivate":
			d, err = h.Svc.Reactivate(ctx, id, p)
		default:
			d, err = h.Svc.Close(ctx, id, p)
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		c.JSON(http.StatusOK, d)
	}
}

func (h *Handler) sell(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	var in struct {
		BuyerID uuid.UUID `json:"buyerId"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.InvalidField("buyerId", "Elige al comprador."))
		return
	}
	d, err := h.Svc.Sell(c.Request.Context(), id, httpx.Current(c), in.BuyerID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}
