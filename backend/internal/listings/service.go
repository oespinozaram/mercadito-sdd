// Package listings: publicaciones, fotos, ciclo de vida y búsqueda (FR-014 a FR-029).
package listings

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/users"
	"github.com/mercadito-biker/backend/internal/zones"
	"gorm.io/gorm"
)

const searchVersionKey = "search:v"

type Service struct {
	DB    *gorm.DB
	Cache *cache.Cache
	Clock clock.Clock
	Store *storage.Store
	Users *users.Service
	Zones *zones.Service
	Hub   realtime.Notifier
	// ShopPromos busca promociones de tienda coincidentes (FR-044); nil si no hay.
	ShopPromos ShopPromoFinder
}

type Card struct {
	ID          uuid.UUID     `json:"id"`
	Title       string        `json:"title"`
	PriceCents  int64         `json:"priceCents"`
	Zone        users.ZoneRef `json:"zone"`
	PublishedAt time.Time     `json:"publishedAt"`
	ThumbURL    string        `json:"thumbUrl"`
	IsPromoted  bool          `json:"isPromoted"`
	Status      string        `json:"status,omitempty"`
	Hidden      *bool         `json:"moderationHidden,omitempty"`
}

type PhotoView struct {
	ID       uuid.UUID `json:"id"`
	URL      string    `json:"url"`
	ThumbURL string    `json:"thumbUrl"`
	Position int       `json:"position"`
}

type Viewer struct {
	IsSeller       bool       `json:"isSeller"`
	CanStartChat   bool       `json:"canStartChat"`
	ConversationID *uuid.UUID `json:"conversationId,omitempty"`
}

type Detail struct {
	Card
	Description string            `json:"description"`
	Category    string            `json:"category"`
	Condition   string            `json:"condition"`
	Status      string            `json:"status"`
	Photos      []PhotoView       `json:"photos"`
	Seller      *users.PublicUser `json:"seller"`
	Viewer      Viewer            `json:"viewer"`
}

type cardRow struct {
	ID          uuid.UUID
	Title       string
	PriceCents  int64
	ZoneID      int
	ZoneName    string
	PublishedAt time.Time
	Thumb       *string
	IsPromoted  bool
	Status      string
	Hidden      bool
	Total       int
}

const cardSelect = `SELECT l.id, l.title, l.price_cents, l.zone_id, z.name AS zone_name, l.published_at,
	(SELECT p.thumb_path FROM listing_photos p WHERE p.listing_id = l.id ORDER BY p.position LIMIT 1) AS thumb,
	EXISTS (SELECT 1 FROM listing_promotions lp WHERE lp.listing_id = l.id AND lp.status = 'active' AND lp.ends_at > @now) AS is_promoted,
	l.status::text AS status, l.moderation_hidden AS hidden
	FROM listings l JOIN zones z ON z.id = l.zone_id `

func (r cardRow) card(withState bool) Card {
	c := Card{ID: r.ID, Title: r.Title, PriceCents: r.PriceCents, Zone: users.ZoneRef{ID: r.ZoneID, Name: r.ZoneName},
		PublishedAt: r.PublishedAt, IsPromoted: r.IsPromoted}
	if r.Thumb != nil {
		c.ThumbURL = storage.URL(*r.Thumb)
	}
	if withState {
		c.Status = r.Status
		h := r.Hidden
		c.Hidden = &h
	}
	return c
}

func (s *Service) bump(ctx context.Context) { s.Cache.Bump(ctx, searchVersionKey) }

var (
	categories = map[string]bool{"bicicleta": true, "componente": true, "accesorio": true, "ropa_equipo": true}
	conditions = map[string]bool{"nuevo": true, "usado": true}
)

const maxPrice = 10_000_000

type CreateInput struct {
	Title, Description, Category, Condition string
	PriceCents                              int64
	Photos                                  []io.Reader
}

func validate(title, desc, category, condition string, price int64, f map[string]string) (string, string) {
	t, err := users.CheckLen("title", title, 3, 100, "El nombre de la pieza")
	if err != nil {
		f["title"] = err.(*httpx.Error).Fields["title"]
	}
	d, err := users.CheckLen("description", desc, 10, 2000, "La descripción")
	if err != nil {
		f["description"] = err.(*httpx.Error).Fields["description"]
	}
	if !categories[category] {
		f["category"] = "Elige una categoría válida."
	}
	if !conditions[condition] {
		f["condition"] = "Elige Nuevo o Usado."
	}
	if price <= 0 || price > maxPrice {
		f["price"] = "El precio debe ser mayor a $0.00 MXN y de máximo $100,000.00 MXN."
	}
	return t, d
}

// Create publica una pieza. Solo ciclistas/mecánicos desbloqueados (FR-009, FR-014, FR-015).
func (s *Service) Create(ctx context.Context, p *httpx.Principal, in CreateInput) (*Detail, error) {
	if p.Role == "shop" {
		return nil, httpx.Err("SHOP_CANNOT_SELL")
	}
	if p.Role != "rider" || !p.IsUnlocked() {
		return nil, httpx.Err("NOT_UNLOCKED")
	}
	f := map[string]string{}
	title, desc := validate(in.Title, in.Description, in.Category, in.Condition, in.PriceCents, f)
	if n := len(in.Photos); n < 1 || n > 10 {
		f["photos"] = "Sube de 1 a 10 fotos."
	}
	if len(f) > 0 {
		return nil, httpx.Invalid(f)
	}

	type saved struct{ name, thumb string }
	var files []saved
	cleanup := func() {
		for _, x := range files {
			s.Store.Delete(x.name, x.thumb)
		}
	}
	for _, r := range in.Photos {
		name, thumb, err := s.Store.Save(r)
		if err != nil {
			cleanup()
			return nil, users.ImageError("photos", err)
		}
		files = append(files, saved{name, thumb})
	}

	l := Listing{SellerID: p.ID, ZoneID: p.ZoneID, Title: title, Description: desc, Category: in.Category,
		Condition: in.Condition, PriceCents: in.PriceCents, Status: "active", PublishedAt: s.Clock.Now()}
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&l).Error; err != nil {
			return err
		}
		for i, x := range files {
			if err := tx.Create(&ListingPhoto{ListingID: l.ID, Position: int16(i), Path: x.name, ThumbPath: x.thumb}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		cleanup()
		return nil, err
	}
	s.bump(ctx)
	return s.Get(ctx, l.ID, p)
}

func (s *Service) owned(ctx context.Context, id uuid.UUID, p *httpx.Principal) (*Listing, error) {
	var l Listing
	if err := s.DB.WithContext(ctx).Where("id = ? AND seller_id = ?", id, p.ID).First(&l).Error; err != nil {
		return nil, httpx.Err("NOT_FOUND")
	}
	return &l, nil
}

type UpdateInput struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Category    *string `json:"category"`
	Condition   *string `json:"condition"`
	PriceCents  *int64  `json:"priceCents"`
}

// Update edita una publicación Activa o Apartada (FR-017).
func (s *Service) Update(ctx context.Context, id uuid.UUID, p *httpx.Principal, in UpdateInput) (*Detail, error) {
	l, err := s.owned(ctx, id, p)
	if err != nil {
		return nil, err
	}
	if l.Status != "active" && l.Status != "reserved" {
		return nil, httpx.Err("LISTING_NOT_EDITABLE")
	}
	title, desc, cat, cond, price := l.Title, l.Description, l.Category, l.Condition, l.PriceCents
	if in.Title != nil {
		title = *in.Title
	}
	if in.Description != nil {
		desc = *in.Description
	}
	if in.Category != nil {
		cat = *in.Category
	}
	if in.Condition != nil {
		cond = *in.Condition
	}
	if in.PriceCents != nil {
		price = *in.PriceCents
	}
	f := map[string]string{}
	title, desc = validate(title, desc, cat, cond, price, f)
	if len(f) > 0 {
		return nil, httpx.Invalid(f)
	}
	err = s.DB.WithContext(ctx).Model(&Listing{}).Where("id = ?", id).Updates(map[string]any{
		"title": title, "description": desc, "category": cat, "condition": cond, "price_cents": price,
		"updated_at": gorm.Expr("now()"),
	}).Error
	if err != nil {
		return nil, err
	}
	s.bump(ctx)
	return s.Get(ctx, id, p)
}

// AddPhotos agrega fotos sin pasar de 10.
func (s *Service) AddPhotos(ctx context.Context, id uuid.UUID, p *httpx.Principal, photos []io.Reader) (*Detail, error) {
	l, err := s.owned(ctx, id, p)
	if err != nil {
		return nil, err
	}
	if l.Status != "active" && l.Status != "reserved" {
		return nil, httpx.Err("LISTING_NOT_EDITABLE")
	}
	var count int64
	s.DB.WithContext(ctx).Model(&ListingPhoto{}).Where("listing_id = ?", id).Count(&count)
	if count+int64(len(photos)) > 10 || len(photos) == 0 {
		return nil, httpx.InvalidField("photos", "Una publicación puede tener de 1 a 10 fotos.")
	}
	var maxPos int
	s.DB.WithContext(ctx).Raw(`SELECT coalesce(max(position), -1) FROM listing_photos WHERE listing_id = ?`, id).Scan(&maxPos)
	for i, r := range photos {
		name, thumb, err := s.Store.Save(r)
		if err != nil {
			return nil, users.ImageError("photos", err)
		}
		if err := s.DB.WithContext(ctx).Create(&ListingPhoto{ListingID: id, Position: int16(maxPos + 1 + i), Path: name, ThumbPath: thumb}).Error; err != nil {
			s.Store.Delete(name, thumb)
			return nil, err
		}
	}
	s.bump(ctx)
	return s.Get(ctx, id, p)
}

// RemovePhoto quita una foto; no se puede quitar la última.
func (s *Service) RemovePhoto(ctx context.Context, id, photoID uuid.UUID, p *httpx.Principal) (*Detail, error) {
	l, err := s.owned(ctx, id, p)
	if err != nil {
		return nil, err
	}
	if l.Status != "active" && l.Status != "reserved" {
		return nil, httpx.Err("LISTING_NOT_EDITABLE")
	}
	var photos []ListingPhoto
	s.DB.WithContext(ctx).Where("listing_id = ?", id).Find(&photos)
	if len(photos) <= 1 {
		return nil, httpx.InvalidField("photos", "La publicación debe conservar al menos una foto.")
	}
	for _, ph := range photos {
		if ph.ID == photoID {
			if err := s.DB.WithContext(ctx).Delete(&ph).Error; err != nil {
				return nil, err
			}
			s.Store.Delete(ph.Path, ph.ThumbPath)
			// Reacomoda para que la foto principal siga siendo la posición 0.
			s.DB.WithContext(ctx).Exec(`UPDATE listing_photos t SET position = r.rn FROM
				(SELECT id, row_number() OVER (ORDER BY position) - 1 AS rn FROM listing_photos WHERE listing_id = ?) r WHERE t.id = r.id`, id)
			s.bump(ctx)
			return s.Get(ctx, id, p)
		}
	}
	return nil, httpx.Err("NOT_FOUND")
}

// Delete borra definitivamente solo si no hay conversaciones (FR-018).
func (s *Service) Delete(ctx context.Context, id uuid.UUID, p *httpx.Principal) error {
	if _, err := s.owned(ctx, id, p); err != nil {
		return err
	}
	var n int64
	s.DB.WithContext(ctx).Table("conversations").Where("listing_id = ?", id).Count(&n)
	if n > 0 {
		return httpx.Err("LISTING_HAS_CONVERSATIONS")
	}
	var photos []ListingPhoto
	s.DB.WithContext(ctx).Where("listing_id = ?", id).Find(&photos)
	if err := s.DB.WithContext(ctx).Delete(&Listing{}, "id = ?", id).Error; err != nil {
		return err
	}
	for _, ph := range photos {
		s.Store.Delete(ph.Path, ph.ThumbPath)
	}
	s.bump(ctx)
	return nil
}

// Get arma el detalle público. viewer puede ser nil (visitante).
func (s *Service) Get(ctx context.Context, id uuid.UUID, viewer *httpx.Principal) (*Detail, error) {
	var r cardRow
	var sellerID uuid.UUID
	var sellerStatus, category, condition, description string
	row := s.DB.WithContext(ctx).Raw(`SELECT c.id, c.title, c.price_cents, c.zone_id, c.zone_name, c.published_at, c.thumb,
		c.is_promoted, c.status, c.hidden, l.seller_id, u.status::text, l.category::text, l.condition::text, l.description
		FROM (`+cardSelect+`WHERE l.id = @id) c JOIN listings l ON l.id = c.id JOIN users u ON u.id = l.seller_id`,
		map[string]any{"now": s.Clock.Now(), "id": id}).Row()
	if err := row.Scan(&r.ID, &r.Title, &r.PriceCents, &r.ZoneID, &r.ZoneName, &r.PublishedAt, &r.Thumb, &r.IsPromoted,
		&r.Status, &r.Hidden, &sellerID, &sellerStatus, &category, &condition, &description); err != nil {
		return nil, httpx.Err("NOT_FOUND")
	}
	isAdmin := viewer != nil && viewer.Role == "admin"
	isSeller := viewer != nil && viewer.ID == sellerID
	if !isAdmin && (r.Hidden || (sellerStatus != "active" && !isSeller)) {
		return nil, httpx.Err("NOT_FOUND")
	}

	d := &Detail{Card: r.card(false), Description: description, Category: category, Condition: condition, Status: r.Status}
	var photos []ListingPhoto
	s.DB.WithContext(ctx).Where("listing_id = ?", id).Order("position").Find(&photos)
	d.Photos = make([]PhotoView, 0, len(photos))
	for _, ph := range photos {
		d.Photos = append(d.Photos, PhotoView{ID: ph.ID, URL: storage.URL(ph.Path), ThumbURL: storage.URL(ph.ThumbPath), Position: int(ph.Position)})
	}
	seller, err := s.Users.PublicProfile(ctx, sellerID)
	if err == nil {
		d.Seller = seller
	}
	d.Viewer.IsSeller = isSeller
	if viewer != nil && !isSeller {
		okRole := viewer.Role == "rider" || (viewer.Role == "shop" && viewer.Status == "active")
		d.Viewer.CanStartChat = okRole && r.Status == "active" && !r.Hidden
		var cidRow struct{ ID uuid.UUID }
		if s.DB.WithContext(ctx).Raw(`SELECT id FROM conversations WHERE listing_id = ? AND buyer_id = ?`, id, viewer.ID).Scan(&cidRow).RowsAffected > 0 {
			d.Viewer.ConversationID = &cidRow.ID
		}
	}
	return d, nil
}

// Mine lista las publicaciones propias con su estado (opcionalmente filtradas).
func (s *Service) Mine(ctx context.Context, p *httpx.Principal, statuses []string) ([]Card, error) {
	q := cardSelect + `WHERE l.seller_id = @seller`
	args := map[string]any{"now": s.Clock.Now(), "seller": p.ID}
	if len(statuses) > 0 {
		q += ` AND l.status::text IN @statuses`
		args["statuses"] = statuses
	}
	q += ` ORDER BY l.published_at DESC`
	var rows []cardRow
	if err := s.DB.WithContext(ctx).Raw(q, args).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]Card, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.card(true))
	}
	return out, nil
}
