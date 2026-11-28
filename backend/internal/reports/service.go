// Package reports: reportes de publicaciones o perfiles sospechosos (FR-048, FR-049).
package reports

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"gorm.io/gorm"
)

type Service struct {
	DB    *gorm.DB
	Clock clock.Clock
}

func (s *Service) Create(ctx context.Context, p *httpx.Principal, targetType string, targetID uuid.UUID, reason string) error {
	reason = strings.TrimSpace(reason)
	if n := utf8.RuneCountInString(reason); n < 10 || n > 1000 {
		return httpx.InvalidField("reason", "Cuéntanos el motivo (de 10 a 1,000 caracteres).")
	}
	r := Report{ReporterID: p.ID, TargetType: targetType, Reason: reason, Status: "open"}
	var table string
	switch targetType {
	case "listing":
		r.TargetListingID, table = &targetID, "listings"
	case "user":
		r.TargetUserID, table = &targetID, "users"
		if targetID == p.ID {
			return httpx.InvalidField("targetId", "No puedes reportarte a ti mismo.")
		}
	default:
		return httpx.InvalidField("targetType", "Elige publicación o perfil.")
	}
	var n int64
	s.DB.WithContext(ctx).Table(table).Where("id = ?", targetID).Count(&n)
	if n == 0 {
		return httpx.Err("NOT_FOUND")
	}
	return s.DB.WithContext(ctx).Create(&r).Error
}

type View struct {
	ID           uuid.UUID  `json:"id"`
	ReporterName string     `json:"reporterName"`
	TargetType   string     `json:"targetType"`
	TargetID     uuid.UUID  `json:"targetId"`
	TargetLabel  string     `json:"targetLabel"`
	Reason       string     `json:"reason"`
	Status       string     `json:"status"`
	Resolution   *string    `json:"resolution"`
	CreatedAt    time.Time  `json:"createdAt"`
	ResolvedAt   *time.Time `json:"resolvedAt"`
}

func (s *Service) List(ctx context.Context, status string) ([]View, error) {
	q := `SELECT r.id, coalesce(rp.display_name, sp.business_name, u.email::text) AS reporter_name, r.target_type::text AS target_type,
		coalesce(r.target_listing_id, r.target_user_id) AS target_id,
		coalesce(l.title, tp.display_name, ts.business_name, 'Perfil') AS target_label,
		r.reason, r.status::text AS status, r.resolution::text AS resolution, r.created_at, r.resolved_at
		FROM reports r JOIN users u ON u.id = r.reporter_id
		LEFT JOIN rider_profiles rp ON rp.user_id = r.reporter_id LEFT JOIN shop_profiles sp ON sp.user_id = r.reporter_id
		LEFT JOIN listings l ON l.id = r.target_listing_id
		LEFT JOIN rider_profiles tp ON tp.user_id = r.target_user_id LEFT JOIN shop_profiles ts ON ts.user_id = r.target_user_id`
	args := []any{}
	if status == "open" || status == "resolved" {
		q += ` WHERE r.status = ?::report_status`
		args = append(args, status)
	}
	var out []View
	if err := s.DB.WithContext(ctx).Raw(q+` ORDER BY r.created_at DESC LIMIT 200`, args...).Scan(&out).Error; err != nil {
		return nil, err
	}
	if out == nil {
		out = []View{}
	}
	return out, nil
}

func (s *Service) Resolve(ctx context.Context, admin uuid.UUID, id uuid.UUID, resolution string) error {
	switch resolution {
	case "confirmed_fraud", "confirmed_other", "dismissed":
	default:
		return httpx.InvalidField("resolution", "Elige cómo se resuelve el reporte.")
	}
	res := s.DB.WithContext(ctx).Exec(`UPDATE reports SET status = 'resolved', resolution = ?::report_resolution, resolved_by = ?, resolved_at = ?, updated_at = now()
		WHERE id = ? AND status = 'open'`, resolution, admin, s.Clock.Now(), id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	return nil
}

type Handler struct{ Svc *Service }

func (h *Handler) Register(session, admin *gin.RouterGroup) {
	session.POST("/reports", h.create)
	admin.GET("/reports", h.list)
	admin.POST("/reports/:id/resolve", h.resolve)
}

func (h *Handler) create(c *gin.Context) {
	var in struct {
		TargetType string    `json:"targetType"`
		TargetID   uuid.UUID `json:"targetId"`
		Reason     string    `json:"reason"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.Create(c.Request.Context(), httpx.Current(c), in.TargetType, in.TargetID, in.Reason); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

func (h *Handler) list(c *gin.Context) {
	rs, err := h.Svc.List(c.Request.Context(), c.Query("status"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rs)
}

func (h *Handler) resolve(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	var in struct {
		Resolution string `json:"resolution"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.Resolve(c.Request.Context(), httpx.Current(c).ID, id, in.Resolution); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
