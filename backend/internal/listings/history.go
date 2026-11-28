package listings

import (
	"context"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

// History lista las publicaciones vendidas o cerradas de un vendedor, en solo lectura (FR-013, FR-021).
// Las ocultas por moderación no se muestran.
func (s *Service) History(ctx context.Context, sellerID uuid.UUID, page int) ([]Card, int, error) {
	if page < 1 {
		page = 1
	}
	args := map[string]any{"now": s.Clock.Now(), "seller": sellerID, "limit": pageSize, "offset": (page - 1) * pageSize}
	var rows []cardRow
	err := s.DB.WithContext(ctx).Raw(cardSelect+`WHERE l.seller_id = @seller AND l.status IN ('sold','closed') AND NOT l.moderation_hidden
		ORDER BY l.closed_at DESC NULLS LAST LIMIT @limit OFFSET @offset`, args).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	var total int
	s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM listings WHERE seller_id = ? AND status IN ('sold','closed') AND NOT moderation_hidden`, sellerID).Scan(&total)
	out := make([]Card, 0, len(rows))
	for _, r := range rows {
		c := r.card(true)
		c.Hidden = nil
		out = append(out, c)
	}
	return out, total, nil
}

func (h *Handler) history(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	if _, err := h.Svc.Users.PublicProfile(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	items, total, err := h.Svc.History(c.Request.Context(), id, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "page": page, "pageSize": pageSize, "total": total})
}
