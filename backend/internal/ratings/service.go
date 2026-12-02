// Package ratings: calificación mutua tras una venta (FR-037 a FR-039).
package ratings

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/users"
	"gorm.io/gorm"
)

type Service struct {
	DB    *gorm.DB
	Users *users.Service
}

type Pending struct {
	Listing struct {
		ID         uuid.UUID `json:"id"`
		Title      string    `json:"title"`
		PriceCents int64     `json:"priceCents"`
		ThumbURL   string    `json:"thumbUrl"`
	} `json:"listing"`
	Counterpart *users.PublicUser `json:"counterpart"`
}

// PendingFor lista las ventas en las que participo y que aún no califiqué (FR-038).
func (s *Service) PendingFor(ctx context.Context, me uuid.UUID) ([]Pending, error) {
	var rows []struct {
		ID         uuid.UUID
		Title      string
		PriceCents int64
		Thumb      *string
		Other      uuid.UUID
	}
	err := s.DB.WithContext(ctx).Raw(`SELECT l.id, l.title, l.price_cents,
		(SELECT p.thumb_path FROM listing_photos p WHERE p.listing_id = l.id ORDER BY p.position LIMIT 1) AS thumb,
		CASE WHEN l.seller_id = @me THEN l.buyer_id ELSE l.seller_id END AS other
		FROM listings l
		WHERE l.status = 'sold' AND (l.seller_id = @me OR l.buyer_id = @me)
		AND NOT EXISTS (SELECT 1 FROM ratings r WHERE r.listing_id = l.id AND r.rater_id = @me)
		ORDER BY l.closed_at DESC`, map[string]any{"me": me}).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]Pending, 0, len(rows))
	for _, r := range rows {
		var p Pending
		p.Listing.ID, p.Listing.Title, p.Listing.PriceCents = r.ID, r.Title, r.PriceCents
		if r.Thumb != nil {
			p.Listing.ThumbURL = storage.URL(*r.Thumb)
		}
		if pu, err := s.Users.PublicProfile(ctx, r.Other); err == nil {
			p.Counterpart = pu
		} else {
			p.Counterpart = &users.PublicUser{ID: r.Other, DisplayName: "Usuario"}
		}
		out = append(out, p)
	}
	return out, nil
}

// Create registra la calificación del participante (una sola vez por venta).
func (s *Service) Create(ctx context.Context, p *httpx.Principal, listingID uuid.UUID, stars int, comment string) error {
	var l struct {
		SellerID uuid.UUID
		BuyerID  *uuid.UUID
		Status   string
	}
	res := s.DB.WithContext(ctx).Raw(`SELECT seller_id, buyer_id, status::text AS status FROM listings WHERE id = ?`, listingID).Scan(&l)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	isSeller := l.SellerID == p.ID
	isBuyer := l.BuyerID != nil && *l.BuyerID == p.ID
	if !isSeller && !isBuyer {
		return httpx.Err("NOT_A_PARTICIPANT")
	}
	if l.Status != "sold" || l.BuyerID == nil {
		return httpx.Err("INVALID_TRANSITION")
	}
	if stars < 1 || stars > 5 {
		return httpx.InvalidField("stars", "Elige de 1 a 5 estrellas.")
	}
	comment = strings.TrimSpace(comment)
	if utf8.RuneCountInString(comment) > 500 {
		return httpx.InvalidField("comment", "El comentario puede tener hasta 500 caracteres.")
	}
	ratee := *l.BuyerID
	if isBuyer {
		ratee = l.SellerID
	}
	r := Rating{ListingID: listingID, RaterID: p.ID, RateeID: ratee, Stars: int16(stars)}
	if comment != "" {
		r.Comment = &comment
	}
	if err := s.DB.WithContext(ctx).Create(&r).Error; err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return httpx.Err("ALREADY_RATED")
		}
		return err
	}
	s.Users.InvalidateProfile(ctx, ratee)
	return nil
}

type Item struct {
	Stars     int       `json:"stars"`
	Comment   *string   `json:"comment"`
	RaterName string    `json:"raterName"`
	CreatedAt time.Time `json:"createdAt"`
}

// List devuelve las calificaciones recibidas (visibles en el perfil público, FR-039).
func (s *Service) List(ctx context.Context, userID uuid.UUID, page int) ([]Item, int, error) {
	if page < 1 {
		page = 1
	}
	var items []Item
	err := s.DB.WithContext(ctx).Raw(`SELECT r.stars, r.comment, coalesce(rp.display_name, sp.business_name, 'Usuario') AS rater_name, r.created_at
		FROM ratings r LEFT JOIN rider_profiles rp ON rp.user_id = r.rater_id LEFT JOIN shop_profiles sp ON sp.user_id = r.rater_id
		WHERE r.ratee_id = ? ORDER BY r.created_at DESC LIMIT 20 OFFSET ?`, userID, (page-1)*20).Scan(&items).Error
	if err != nil {
		return nil, 0, err
	}
	var total int
	s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM ratings WHERE ratee_id = ?`, userID).Scan(&total)
	if items == nil {
		items = []Item{}
	}
	return items, total, nil
}

type Handler struct{ Svc *Service }

func (h *Handler) Register(public, session *gin.RouterGroup) {
	session.GET("/me/pending-ratings", h.pending)
	session.POST("/listings/:id/ratings", h.create)
	public.GET("/users/:id/ratings", httpx.RequireVerified(), h.list)
}

func (h *Handler) pending(c *gin.Context) {
	ps, err := h.Svc.PendingFor(c.Request.Context(), httpx.Current(c).ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, ps)
}

func (h *Handler) create(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	var in struct {
		Stars   int    `json:"stars"`
		Comment string `json:"comment"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.Create(c.Request.Context(), httpx.Current(c), id, in.Stars, in.Comment); err != nil {
		httpx.Fail(c, err)
		return
	}
	c.Status(http.StatusCreated)
}

func (h *Handler) list(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	items, total, err := h.Svc.List(c.Request.Context(), id, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "page": page, "pageSize": 20, "total": total})
}
