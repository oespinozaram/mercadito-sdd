// Package admin: gestión de usuarios, moderación y métricas para el administrador (FR-045 a FR-051).
package admin

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/trust"
	"github.com/mercadito-biker/backend/internal/users"
	"gorm.io/gorm"
)

type Service struct {
	DB       *gorm.DB
	Cache    *cache.Cache
	Clock    clock.Clock
	Hub      realtime.Notifier
	Sessions *httpx.Sessions
	Trust    *trust.Service
	Users    *users.Service
}

type UserRow struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	UnlockStatus string    `json:"unlockStatus"`
	ZoneName     *string   `json:"zoneName"`
	Name         *string   `json:"name"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (s *Service) ListUsers(ctx context.Context, q, role, status string, page int) ([]UserRow, int, error) {
	if page < 1 {
		page = 1
	}
	where, args := []string{"1=1"}, []any{}
	if q = strings.TrimSpace(q); q != "" {
		where = append(where, `(u.email::text ILIKE ? OR rp.display_name ILIKE ? OR sp.business_name ILIKE ?)`)
		like := "%" + q + "%"
		args = append(args, like, like, like)
	}
	if role != "" {
		where = append(where, `u.role::text = ?`)
		args = append(args, role)
	}
	if status != "" {
		where = append(where, `u.status::text = ?`)
		args = append(args, status)
	}
	from := ` FROM users u LEFT JOIN zones z ON z.id = u.zone_id LEFT JOIN rider_profiles rp ON rp.user_id = u.id
		LEFT JOIN shop_profiles sp ON sp.user_id = u.id WHERE ` + strings.Join(where, " AND ")
	var rows []UserRow
	err := s.DB.WithContext(ctx).Raw(`SELECT u.id, u.email::text AS email, u.role::text AS role, u.status::text AS status,
		u.unlock_status::text AS unlock_status, z.name AS zone_name, coalesce(rp.display_name, sp.business_name) AS name, u.created_at`+
		from+` ORDER BY u.created_at DESC LIMIT 25 OFFSET ?`, append(args, (page-1)*25)...).Scan(&rows).Error
	if err != nil {
		return nil, 0, err
	}
	var total int
	s.DB.WithContext(ctx).Raw(`SELECT count(*)`+from, args...).Scan(&total)
	if rows == nil {
		rows = []UserRow{}
	}
	return rows, total, nil
}

type listingRow struct {
	ID               uuid.UUID `json:"id"`
	Title            string    `json:"title"`
	PriceCents       int64     `json:"priceCents"`
	Status           string    `json:"status"`
	ModerationHidden bool      `json:"moderationHidden"`
	PublishedAt      time.Time `json:"publishedAt"`
}

type personRow struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

type ratingRow struct {
	Stars     int     `json:"stars"`
	Comment   *string `json:"comment"`
	RaterName string  `json:"raterName"`
}

type promoRow struct {
	ID       uuid.UUID  `json:"id"`
	Type     string     `json:"type"`
	Title    string     `json:"title"`
	Status   string     `json:"status"`
	EndsAt   *time.Time `json:"endsAt"`
	Total    int64      `json:"totalCents"`
	Derived  string     `json:"derivedStatus"`
	Activate *time.Time `json:"activatedAt"`
}

// Detail es la ficha completa de un usuario (FR-046): incluye el teléfono privado.
func (s *Service) Detail(ctx context.Context, id uuid.UUID) (map[string]any, error) {
	me, err := s.Users.Me(ctx, id)
	if err != nil {
		return nil, err
	}
	me.EmailVerified = nil // solo lo ve la propia cuenta (spec 003, FR-021)
	db := s.DB.WithContext(ctx)
	var listings, purchases []listingRow
	db.Raw(`SELECT id, title, price_cents, status::text AS status, moderation_hidden, published_at FROM listings WHERE seller_id = ? ORDER BY published_at DESC`, id).Scan(&listings)
	db.Raw(`SELECT id, title, price_cents, status::text AS status, moderation_hidden, published_at FROM listings WHERE buyer_id = ? ORDER BY closed_at DESC`, id).Scan(&purchases)
	sales := []listingRow{}
	for _, l := range listings {
		if l.Status == "sold" {
			sales = append(sales, l)
		}
	}
	var given, received []personRow
	db.Raw(`SELECT e.endorsee_id AS id, coalesce(rp.display_name, 'Usuario') AS name FROM endorsements e LEFT JOIN rider_profiles rp ON rp.user_id = e.endorsee_id WHERE e.endorser_id = ?`, id).Scan(&given)
	db.Raw(`SELECT e.endorser_id AS id, coalesce(rp.display_name, 'Usuario') AS name FROM endorsements e LEFT JOIN rider_profiles rp ON rp.user_id = e.endorser_id WHERE e.endorsee_id = ?`, id).Scan(&received)
	var ratings []ratingRow
	db.Raw(`SELECT r.stars, r.comment, coalesce(rp.display_name, sp.business_name, 'Usuario') AS rater_name FROM ratings r
		LEFT JOIN rider_profiles rp ON rp.user_id = r.rater_id LEFT JOIN shop_profiles sp ON sp.user_id = r.rater_id WHERE r.ratee_id = ? ORDER BY r.created_at DESC`, id).Scan(&ratings)
	now := s.Clock.Now()
	var promos []promoRow
	db.Raw(`SELECT sp.id, 'shop' AS type, sp.title, sp.status::text AS status, sp.ends_at, sp.total_cents AS total, sp.activated_at AS activate,
		CASE WHEN sp.status = 'active' AND sp.ends_at <= ? THEN 'expired' ELSE sp.status::text END AS derived
		FROM shop_promotions sp WHERE sp.shop_id = ?
		UNION ALL
		SELECT lp.id, 'listing', l.title, lp.status::text, lp.ends_at, lp.price_cents, lp.activated_at,
		CASE WHEN lp.status = 'active' AND lp.ends_at <= ? THEN 'expired' ELSE lp.status::text END
		FROM listing_promotions lp JOIN listings l ON l.id = lp.listing_id WHERE l.seller_id = ?`, now, id, now, id).Scan(&promos)

	nz := func(v []listingRow) []listingRow {
		if v == nil {
			return []listingRow{}
		}
		return v
	}
	np := func(v []personRow) []personRow {
		if v == nil {
			return []personRow{}
		}
		return v
	}
	if ratings == nil {
		ratings = []ratingRow{}
	}
	if promos == nil {
		promos = []promoRow{}
	}
	return map[string]any{
		"user": me, "listings": nz(listings), "purchases": nz(purchases), "sales": nz(sales),
		"endorsementsGiven": np(given), "endorsementsReceived": np(received), "ratings": ratings, "promotions": promos,
	}, nil
}

type convRow struct {
	ID            uuid.UUID `json:"id"`
	ListingID     uuid.UUID `json:"listingId"`
	ListingTitle  string    `json:"listingTitle"`
	BuyerName     string    `json:"buyerName"`
	SellerName    string    `json:"sellerName"`
	MessagesCount int       `json:"messagesCount"`
}

func (s *Service) Conversations(ctx context.Context, id uuid.UUID) ([]convRow, error) {
	var rows []convRow
	err := s.DB.WithContext(ctx).Raw(`SELECT c.id, l.id AS listing_id, l.title AS listing_title,
		coalesce(bp.display_name, bs.business_name, 'Usuario') AS buyer_name, coalesce(sp.display_name, ss.business_name, 'Usuario') AS seller_name,
		(SELECT count(*) FROM messages m WHERE m.conversation_id = c.id) AS messages_count
		FROM conversations c JOIN listings l ON l.id = c.listing_id
		LEFT JOIN rider_profiles bp ON bp.user_id = c.buyer_id LEFT JOIN shop_profiles bs ON bs.user_id = c.buyer_id
		LEFT JOIN rider_profiles sp ON sp.user_id = l.seller_id LEFT JOIN shop_profiles ss ON ss.user_id = l.seller_id
		WHERE c.buyer_id = ? OR l.seller_id = ? ORDER BY c.created_at DESC`, id, id).Scan(&rows).Error
	if rows == nil {
		rows = []convRow{}
	}
	return rows, err
}

// Suspend cierra la cuenta: sin sesiones, sin WebSocket, sus publicaciones salen de la búsqueda
// y sus avales dejan de contar (FR-049).
func (s *Service) Suspend(ctx context.Context, id uuid.UUID) error {
	res := s.DB.WithContext(ctx).Exec(`UPDATE users SET status = 'suspended', updated_at = now() WHERE id = ? AND role <> 'admin'`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	if err := s.Sessions.DeleteAllFor(id); err != nil {
		return err
	}
	s.Hub.CloseUser(id, 4001, "cuenta suspendida")
	s.after(ctx, id)
	return s.Trust.RecalculateEndorsees(ctx, id)
}

func (s *Service) Reactivate(ctx context.Context, id uuid.UUID) error {
	res := s.DB.WithContext(ctx).Exec(`UPDATE users SET status = 'active', updated_at = now() WHERE id = ? AND status = 'suspended'`, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	s.after(ctx, id)
	return s.Trust.RecalculateEndorsees(ctx, id)
}

func (s *Service) after(ctx context.Context, id uuid.UUID) {
	s.Cache.Bump(ctx, "search:v")
	s.Users.InvalidateProfile(ctx, id)
}

// ReviewShop aprueba o rechaza una cuenta de tienda (FR-047).
func (s *Service) ReviewShop(ctx context.Context, admin, id uuid.UUID, approve bool) error {
	status := "rejected"
	if approve {
		status = "active"
	}
	res := s.DB.WithContext(ctx).Exec(`UPDATE users SET status = ?::user_status, updated_at = now() WHERE id = ? AND role = 'shop' AND status IN ('pending_review','rejected')`, status, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	s.after(ctx, id)
	return s.DB.WithContext(ctx).Exec(`UPDATE shop_profiles SET reviewed_by = ?, reviewed_at = ?, updated_at = now() WHERE user_id = ?`, admin, s.Clock.Now(), id).Error
}

// SetHidden oculta o muestra una publicación por moderación (FR-016, FR-049).
func (s *Service) SetHidden(ctx context.Context, listingID uuid.UUID, hidden bool) error {
	var sellerRow struct{ SellerID uuid.UUID }
	res := s.DB.WithContext(ctx).Raw(`UPDATE listings SET moderation_hidden = ?, updated_at = now() WHERE id = ? RETURNING seller_id`, hidden, listingID).Scan(&sellerRow)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	s.after(ctx, sellerRow.SellerID)
	return nil
}

type Handler struct{ Svc *Service }

func uid(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) Register(admin *gin.RouterGroup) {
	admin.GET("/users", h.users)
	admin.GET("/users/:id", h.detail)
	admin.GET("/users/:id/conversations", h.conversations)
	admin.POST("/users/:id/suspend", h.act("suspend"))
	admin.POST("/users/:id/reactivate", h.act("reactivate"))
	admin.POST("/shops/:id/approve", h.act("approve"))
	admin.POST("/shops/:id/reject", h.act("reject"))
	admin.POST("/listings/:id/hide", h.act("hide"))
	admin.POST("/listings/:id/unhide", h.act("unhide"))
	admin.GET("/metrics", h.metrics)
}

func (h *Handler) users(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	rows, total, err := h.Svc.ListUsers(c.Request.Context(), c.Query("q"), c.Query("role"), c.Query("status"), page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": rows, "page": page, "pageSize": 25, "total": total})
}

func (h *Handler) detail(c *gin.Context) {
	id, ok := uid(c)
	if !ok {
		return
	}
	d, err := h.Svc.Detail(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) conversations(c *gin.Context) {
	id, ok := uid(c)
	if !ok {
		return
	}
	rows, err := h.Svc.Conversations(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, rows)
}

func (h *Handler) act(action string) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := uid(c)
		if !ok {
			return
		}
		ctx, me := c.Request.Context(), httpx.Current(c)
		var err error
		switch action {
		case "suspend":
			err = h.Svc.Suspend(ctx, id)
		case "reactivate":
			err = h.Svc.Reactivate(ctx, id)
		case "approve":
			err = h.Svc.ReviewShop(ctx, me.ID, id, true)
		case "reject":
			err = h.Svc.ReviewShop(ctx, me.ID, id, false)
		case "hide":
			err = h.Svc.SetHidden(ctx, id, true)
		case "unhide":
			err = h.Svc.SetHidden(ctx, id, false)
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.NoContent(c)
	}
}
