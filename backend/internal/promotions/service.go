// Package promotions: promoción de publicaciones (30 días) y de servicios de tienda (FR-040 a FR-044).
// El pago es fuera de la app: el administrador activa la promoción al confirmarlo.
package promotions

import (
	"context"
	"io"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/platform/textnorm"
	"github.com/mercadito-biker/backend/internal/settings"
	"github.com/mercadito-biker/backend/internal/users"
	"gorm.io/gorm"
)

const promoDays = 30

type Service struct {
	DB       *gorm.DB
	Cache    *cache.Cache
	Clock    clock.Clock
	Store    *storage.Store
	Settings *settings.Service
}

type Requested struct {
	ID                  uuid.UUID `json:"id"`
	Status              string    `json:"status"`
	PriceCents          int64     `json:"priceCents,omitempty"`
	TotalCents          int64     `json:"totalCents,omitempty"`
	PaymentInstructions string    `json:"paymentInstructions"`
}

func (s *Service) bump(ctx context.Context) { s.Cache.Bump(ctx, "search:v") }

// RequestListing solicita promocionar una publicación Activa por 30 días (FR-040, FR-042).
func (s *Service) RequestListing(ctx context.Context, p *httpx.Principal, listingID uuid.UUID) (*Requested, error) {
	var l struct{ Status string }
	res := s.DB.WithContext(ctx).Raw(`SELECT status::text AS status FROM listings WHERE id = ? AND seller_id = ?`, listingID, p.ID).Scan(&l)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, httpx.Err("NOT_FOUND")
	}
	if l.Status != "active" {
		return nil, httpx.Err("LISTING_NOT_ACTIVE")
	}
	var busy int64
	s.DB.WithContext(ctx).Table("listing_promotions").Where(
		"listing_id = ? AND (status = 'pending' OR (status = 'active' AND ends_at > ?))", listingID, s.Clock.Now()).Count(&busy)
	if busy > 0 {
		return nil, httpx.Err("PROMOTION_ALREADY_PENDING")
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		return nil, err
	}
	lp := ListingPromotion{ListingID: listingID, PriceCents: cfg.ListingPromoPriceCents, Status: "pending"}
	if err := s.DB.WithContext(ctx).Create(&lp).Error; err != nil {
		return nil, err
	}
	return &Requested{ID: lp.ID, Status: "pending", PriceCents: lp.PriceCents, PaymentInstructions: cfg.PaymentInstructions}, nil
}

type ShopInput struct {
	Title, Description, Keywords string
	Months                       int
	Image                        io.Reader
}

// RequestShop solicita promocionar servicios u ofertas de una tienda por 1 a 12 meses (FR-041).
func (s *Service) RequestShop(ctx context.Context, p *httpx.Principal, in ShopInput) (*Requested, error) {
	if p.Role != "shop" {
		return nil, httpx.Err("FORBIDDEN")
	}
	if p.Status != "active" {
		return nil, httpx.Err("SHOP_PENDING_REVIEW")
	}
	f := map[string]string{}
	title, err := users.CheckLen("title", in.Title, 3, 100, "El título")
	if err != nil {
		f["title"] = err.(*httpx.Error).Fields["title"]
	}
	desc := strings.TrimSpace(in.Description)
	if n := utf8.RuneCountInString(desc); n < 10 || n > 1000 {
		f["description"] = "La descripción debe tener de 10 a 1000 caracteres."
	}
	words := textnorm.Words(in.Keywords)
	valid := words[:0:0]
	for _, w := range words {
		if n := utf8.RuneCountInString(w); n >= 2 && n <= 30 {
			valid = append(valid, w)
		}
	}
	if len(valid) < 1 || len(valid) > 10 {
		f["keywords"] = "Escribe de 1 a 10 palabras clave (por ejemplo: cadena, ajuste)."
	}
	if in.Months < 1 || in.Months > 12 {
		f["months"] = "Elige de 1 a 12 meses."
	}
	if in.Image == nil {
		f["image"] = "Sube una imagen para tu promoción."
	}
	if len(f) > 0 {
		return nil, httpx.Invalid(f)
	}
	name, _, err := s.Store.Save(in.Image)
	if err != nil {
		return nil, users.ImageError("image", err)
	}
	cfg, err := s.Settings.Get(ctx)
	if err != nil {
		s.Store.Delete(name)
		return nil, err
	}
	sp := ShopPromotion{ShopID: p.ID, Title: title, Description: desc, ImagePath: name, Keywords: pq.StringArray(valid),
		Months: int16(in.Months), UnitPriceCents: cfg.ShopPromoMonthlyPriceCents,
		TotalCents: cfg.ShopPromoMonthlyPriceCents * int64(in.Months), Status: "pending"}
	if err := s.DB.WithContext(ctx).Create(&sp).Error; err != nil {
		s.Store.Delete(name)
		return nil, err
	}
	return &Requested{ID: sp.ID, Status: "pending", TotalCents: sp.TotalCents, PaymentInstructions: cfg.PaymentInstructions}, nil
}

// Activate confirma el pago: fija el inicio y el fin y reordena la búsqueda (FR-042).
func (s *Service) Activate(ctx context.Context, admin uuid.UUID, kind string, id uuid.UUID) error {
	now := s.Clock.Now()
	var res *gorm.DB
	switch kind {
	case "listing":
		res = s.DB.WithContext(ctx).Exec(`UPDATE listing_promotions SET status = 'active', activated_at = ?, ends_at = ?, reviewed_by = ?, updated_at = now()
			WHERE id = ? AND status = 'pending'`, now, now.Add(promoDays*24*time.Hour), admin, id)
	case "shop":
		res = s.DB.WithContext(ctx).Exec(`UPDATE shop_promotions SET status = 'active', activated_at = ?, ends_at = ?::timestamptz + (months * ? * interval '1 day'), reviewed_by = ?, updated_at = now()
			WHERE id = ? AND status = 'pending'`, now, now, promoDays, admin, id)
	default:
		return httpx.Err("NOT_FOUND")
	}
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	s.bump(ctx)
	return nil
}

func (s *Service) Reject(ctx context.Context, admin uuid.UUID, kind string, id uuid.UUID) error {
	table := map[string]string{"listing": "listing_promotions", "shop": "shop_promotions"}[kind]
	if table == "" {
		return httpx.Err("NOT_FOUND")
	}
	res := s.DB.WithContext(ctx).Exec(`UPDATE `+table+` SET status = 'rejected', reviewed_by = ?, updated_at = now() WHERE id = ? AND status = 'pending'`, admin, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return httpx.Err("NOT_FOUND")
	}
	return nil
}

type Item struct {
	ID            uuid.UUID  `json:"id"`
	Type          string     `json:"type"`
	Title         string     `json:"title"`
	Owner         string     `json:"owner,omitempty"`
	Status        string     `json:"status"`
	DerivedStatus string     `json:"derivedStatus"`
	TotalCents    int64      `json:"totalCents"`
	Months        int        `json:"months"`
	ActivatedAt   *time.Time `json:"activatedAt"`
	EndsAt        *time.Time `json:"endsAt"`
	CreatedAt     time.Time  `json:"createdAt"`
	ImagePath     string     `json:"-"`
	ImageURL      string     `json:"imageUrl,omitempty"` // solo las de tienda llevan imagen propia
}

// withImages convierte la ruta guardada de la imagen en su URL pública.
func withImages(items []Item) []Item {
	if items == nil {
		return []Item{}
	}
	for i := range items {
		items[i].ImageURL = storage.URL(items[i].ImagePath)
	}
	return items
}

const itemsSQL = `
	SELECT x.* FROM (
		SELECT sp.id, 'shop' AS type, sp.title, coalesce(sh.business_name, '') AS owner, sp.status::text AS status,
			CASE WHEN sp.status = 'active' AND sp.ends_at <= @now THEN 'expired' ELSE sp.status::text END AS derived_status,
			sp.total_cents, sp.months::int AS months, sp.activated_at, sp.ends_at, sp.created_at, sp.shop_id AS owner_id, sp.image_path
		FROM shop_promotions sp LEFT JOIN shop_profiles sh ON sh.user_id = sp.shop_id
		UNION ALL
		SELECT lp.id, 'listing', l.title, coalesce(rp.display_name, ''), lp.status::text,
			CASE WHEN lp.status = 'active' AND lp.ends_at <= @now THEN 'expired' ELSE lp.status::text END,
			lp.price_cents, 1, lp.activated_at, lp.ends_at, lp.created_at, l.seller_id, ''
		FROM listing_promotions lp JOIN listings l ON l.id = lp.listing_id LEFT JOIN rider_profiles rp ON rp.user_id = l.seller_id
	) x `

// Mine lista las promociones del usuario con su estado derivado (el vencimiento no se guarda, se deduce).
func (s *Service) Mine(ctx context.Context, me uuid.UUID) ([]Item, error) {
	var out []Item
	err := s.DB.WithContext(ctx).Raw(itemsSQL+`WHERE x.owner_id = @me ORDER BY x.created_at DESC`, map[string]any{"now": s.Clock.Now(), "me": me}).Scan(&out).Error
	return withImages(out), err
}

// AdminList filtra por tipo y estado derivado (pending, active, expired, rejected).
func (s *Service) AdminList(ctx context.Context, kind, status string) ([]Item, error) {
	q, args := itemsSQL+`WHERE 1=1`, map[string]any{"now": s.Clock.Now()}
	if kind == "listing" || kind == "shop" {
		q += ` AND x.type = @kind`
		args["kind"] = kind
	}
	if status != "" {
		q += ` AND x.derived_status = @status`
		args["status"] = status
	}
	var out []Item
	err := s.DB.WithContext(ctx).Raw(q+` ORDER BY x.created_at DESC LIMIT 200`, args).Scan(&out).Error
	return withImages(out), err
}

type ShopPromoCard struct {
	ID   uuid.UUID `json:"id"`
	Shop struct {
		ID           uuid.UUID     `json:"id"`
		BusinessName string        `json:"businessName"`
		LogoURL      string        `json:"logoUrl,omitempty"`
		Zone         users.ZoneRef `json:"zone"`
	} `json:"shop"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
}

type promoRow struct {
	ID           uuid.UUID
	ShopID       uuid.UUID
	BusinessName string
	LogoPath     *string
	ZoneID       int
	ZoneName     string
	Title        string
	Description  string
	ImagePath    string
}

func (r promoRow) card() ShopPromoCard {
	var c ShopPromoCard
	c.ID, c.Title, c.Description, c.ImageURL = r.ID, r.Title, r.Description, storage.URL(r.ImagePath)
	c.Shop.ID, c.Shop.BusinessName, c.Shop.Zone = r.ShopID, r.BusinessName, users.ZoneRef{ID: r.ZoneID, Name: r.ZoneName}
	if r.LogoPath != nil {
		c.Shop.LogoURL = storage.URL(*r.LogoPath)
	}
	return c
}

const cardSQL = `SELECT sp.id, sp.shop_id, sh.business_name, sh.logo_path, u.zone_id, z.name AS zone_name, sp.title, sp.description, sp.image_path
	FROM shop_promotions sp JOIN users u ON u.id = sp.shop_id JOIN shop_profiles sh ON sh.user_id = sp.shop_id JOIN zones z ON z.id = u.zone_id
	WHERE sp.status = 'active' AND sp.ends_at > @now AND u.status = 'active' `

// Find implementa listings.ShopPromoFinder: coincide por palabra clave y por zona, máximo 3 (FR-044).
func (s *Service) Find(ctx context.Context, words []string, zoneIDs []int) (any, error) {
	var rows []promoRow
	q := strings.Replace(cardSQL, "@now", "?", 1) + `AND sp.keywords && ?::text[] AND u.zone_id IN ? ORDER BY sp.activated_at DESC LIMIT 3`
	err := s.DB.WithContext(ctx).Raw(q, s.Clock.Now(), pq.StringArray(words), zoneIDs).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]ShopPromoCard, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.card())
	}
	return out, nil
}

// ForShop devuelve las promociones vigentes de una tienda para su perfil público (FR-007).
func (s *Service) ForShop(ctx context.Context, shopID uuid.UUID) ([]ShopPromoCard, error) {
	var rows []promoRow
	if err := s.DB.WithContext(ctx).Raw(cardSQL+`AND sp.shop_id = @shop ORDER BY sp.activated_at DESC`, map[string]any{"now": s.Clock.Now(), "shop": shopID}).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ShopPromoCard, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.card())
	}
	return out, nil
}
