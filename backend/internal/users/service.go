// Package users administra perfiles de ciclista/mecánico y de tienda, y su vista pública.
package users

import (
	"context"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/settings"
	"gorm.io/gorm"
)

type Service struct {
	DB       *gorm.DB
	Cache    *cache.Cache
	Store    *storage.Store
	Settings *settings.Service
}

type ZoneRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// PublicUser es la vista pública: NUNCA incluye correo ni el teléfono de un ciclista/mecánico (FR-006, FR-008).
// El teléfono solo aparece para tiendas, porque es el teléfono del negocio (FR-007).
type PublicUser struct {
	ID               uuid.UUID `json:"id"`
	Role             string    `json:"role"`
	DisplayName      string    `json:"displayName"`
	Label            *string   `json:"label,omitempty"`
	PhotoURL         string    `json:"photoUrl,omitempty"`
	Zone             ZoneRef   `json:"zone"`
	EndorsementCount *int      `json:"endorsementCount,omitempty"`
	RatingAvg        *float64  `json:"ratingAvg,omitempty"`
	RatingCount      int       `json:"ratingCount"`
	SalesCount       *int      `json:"salesCount,omitempty"`
	BusinessName     string    `json:"businessName,omitempty"`
	Address          string    `json:"address,omitempty"`
	Phone            string    `json:"phone,omitempty"`
	LogoURL          string    `json:"logoUrl,omitempty"`
}

// Me es la vista privada de la propia cuenta. EmailVerified siempre llega a la propia cuenta; la
// ficha del administrador, que reutiliza Me, lo quita (spec 003, FR-021).
type Me struct {
	ID               uuid.UUID      `json:"id"`
	Email            string         `json:"email"`
	Role             string         `json:"role"`
	Status           string         `json:"status"`
	EmailVerified    *bool          `json:"emailVerified,omitempty"`
	Zone             *ZoneRef       `json:"zone,omitempty"`
	UnlockStatus     string         `json:"unlockStatus,omitempty"`
	EndorsementCount *int           `json:"endorsementCount,omitempty"`
	MinEndorsements  *int           `json:"minEndorsements,omitempty"`
	Profile          map[string]any `json:"profile,omitempty"`
}

var phoneRe = regexp.MustCompile(`^[0-9]{10}$`)

// NormalizePhone quita espacios, guiones y paréntesis, y exige 10 dígitos.
func NormalizePhone(s string) (string, bool) {
	clean := strings.NewReplacer(" ", "", "-", "", "(", "", ")", "").Replace(s)
	return clean, phoneRe.MatchString(clean)
}

func CheckLen(field, v string, min, max int, label string) (string, error) {
	v = strings.TrimSpace(v)
	if n := utf8.RuneCountInString(v); n < min || n > max {
		return "", httpx.InvalidField(field, fmt.Sprintf("%s debe tener de %d a %d caracteres.", label, min, max))
	}
	return v, nil
}

type row struct {
	ID            uuid.UUID
	Email         string
	Role          string
	Status        string
	EmailVerified bool
	ZoneID        *int
	ZoneName      *string
	UnlockStatus  string
	DisplayName   *string
	Label         *string
	Phone         *string
	PhotoPath     *string
	BusinessName  *string
	Address       *string
	ShopPhone     *string
	LogoPath      *string
}

func (s *Service) loadRow(ctx context.Context, id uuid.UUID) (*row, error) {
	var r row
	res := s.DB.WithContext(ctx).Raw(`SELECT u.id, u.email::text AS email, u.role::text AS role, u.status::text AS status,
		(u.role = 'admin' OR u.email_verified_at IS NOT NULL) AS email_verified,
		u.zone_id, z.name AS zone_name, u.unlock_status::text AS unlock_status,
		rp.display_name, rp.label::text AS label, rp.phone, rp.photo_path,
		sp.business_name, sp.address, sp.phone AS shop_phone, sp.logo_path
		FROM users u
		LEFT JOIN zones z ON z.id = u.zone_id
		LEFT JOIN rider_profiles rp ON rp.user_id = u.id
		LEFT JOIN shop_profiles sp ON sp.user_id = u.id
		WHERE u.id = ?`, id).Scan(&r)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, httpx.Err("NOT_FOUND")
	}
	return &r, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// EndorsementCount cuenta los avales válidos: de avaladores activos y desbloqueados.
func (s *Service) EndorsementCount(ctx context.Context, id uuid.UUID) (int, error) {
	var n int
	err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM endorsements e JOIN users u ON u.id = e.endorser_id
		WHERE e.endorsee_id = ? AND u.status = 'active' AND u.unlock_status IN ('endorsements','admin')`, id).Scan(&n).Error
	return n, err
}

// Me devuelve la vista privada de la cuenta.
func (s *Service) Me(ctx context.Context, id uuid.UUID) (*Me, error) {
	r, err := s.loadRow(ctx, id)
	if err != nil {
		return nil, err
	}
	m := &Me{ID: r.ID, Email: r.Email, Role: r.Role, Status: r.Status, EmailVerified: &r.EmailVerified}
	if r.ZoneID != nil {
		m.Zone = &ZoneRef{ID: *r.ZoneID, Name: deref(r.ZoneName)}
	}
	switch r.Role {
	case "rider":
		m.UnlockStatus = r.UnlockStatus
		n, err := s.EndorsementCount(ctx, id)
		if err != nil {
			return nil, err
		}
		st, err := s.Settings.Get(ctx)
		if err != nil {
			return nil, err
		}
		min := int(st.MinEndorsements)
		m.EndorsementCount, m.MinEndorsements = &n, &min
		m.Profile = map[string]any{
			"displayName": deref(r.DisplayName), "label": deref(r.Label),
			"phone": deref(r.Phone), "photoUrl": storage.URL(deref(r.PhotoPath)),
		}
	case "shop":
		m.Profile = map[string]any{
			"businessName": deref(r.BusinessName), "address": deref(r.Address),
			"phone": deref(r.ShopPhone), "logoUrl": storage.URL(deref(r.LogoPath)),
		}
	}
	return m, nil
}

func profileKey(id uuid.UUID) string { return "profile:" + id.String() }

// PublicProfile arma la vista pública (cacheada 5 min). Cuentas suspendidas o sin aprobar dan 404.
func (s *Service) PublicProfile(ctx context.Context, id uuid.UUID) (*PublicUser, error) {
	pu, err := cache.GetOrSetJSON(ctx, s.Cache, profileKey(id), 5*time.Minute, func() (*PublicUser, error) {
		return s.buildPublic(ctx, id)
	})
	return pu, err
}

func (s *Service) buildPublic(ctx context.Context, id uuid.UUID) (*PublicUser, error) {
	r, err := s.loadRow(ctx, id)
	if err != nil {
		return nil, err
	}
	if r.Status != "active" || r.Role == "admin" {
		return nil, httpx.Err("NOT_FOUND")
	}
	pu := &PublicUser{ID: r.ID, Role: r.Role, Zone: ZoneRef{ID: deref0(r.ZoneID), Name: deref(r.ZoneName)}}
	var agg struct {
		Avg *float64
		N   int
	}
	if err := s.DB.WithContext(ctx).Raw(`SELECT avg(stars)::float8 AS avg, count(*) AS n FROM ratings WHERE ratee_id = ?`, id).Scan(&agg).Error; err != nil {
		return nil, err
	}
	pu.RatingCount = agg.N
	if agg.Avg != nil {
		v := float64(int(*agg.Avg*10+0.5)) / 10
		pu.RatingAvg = &v
	}
	if r.Role == "rider" {
		pu.DisplayName, pu.Label = deref(r.DisplayName), r.Label
		pu.PhotoURL = storage.URL(deref(r.PhotoPath))
		n, err := s.EndorsementCount(ctx, id)
		if err != nil {
			return nil, err
		}
		pu.EndorsementCount = &n
		var sales int
		if err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM listings WHERE seller_id = ? AND status = 'sold'`, id).Scan(&sales).Error; err != nil {
			return nil, err
		}
		pu.SalesCount = &sales
	} else {
		pu.DisplayName = deref(r.BusinessName)
		pu.BusinessName, pu.Address, pu.Phone = deref(r.BusinessName), deref(r.Address), deref(r.ShopPhone)
		pu.LogoURL = storage.URL(deref(r.LogoPath))
	}
	return pu, nil
}

func deref0(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

// InvalidateProfile borra la caché del perfil público.
func (s *Service) InvalidateProfile(ctx context.Context, ids ...uuid.UUID) {
	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = profileKey(id)
	}
	s.Cache.Delete(ctx, keys...)
}

// ProfileInput agrupa los campos editables de ambos tipos de cuenta.
type ProfileInput struct {
	DisplayName  *string `json:"displayName"`
	Label        *string `json:"label"`
	Phone        *string `json:"phone"`
	BusinessName *string `json:"businessName"`
	Address      *string `json:"address"`
	ZoneID       *int    `json:"zoneId"`
}

// UpdateProfile edita el perfil de la cuenta (FR-004). El cambio de zona mueve sus publicaciones activas.
func (s *Service) UpdateProfile(ctx context.Context, userID uuid.UUID, role string, in ProfileInput) error {
	err := s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if in.ZoneID != nil {
			var n int64
			if err := tx.Table("zones").Where("id = ? AND active", *in.ZoneID).Count(&n).Error; err != nil {
				return err
			}
			if n == 0 {
				return httpx.InvalidField("zoneId", "Elige una zona disponible.")
			}
			if err := tx.Exec(`UPDATE users SET zone_id = ?, updated_at = now() WHERE id = ?`, *in.ZoneID, userID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`UPDATE listings SET zone_id = ?, updated_at = now() WHERE seller_id = ? AND status IN ('active','reserved')`, *in.ZoneID, userID).Error; err != nil {
				return err
			}
		}
		set := map[string]any{"updated_at": gorm.Expr("now()")}
		table := "rider_profiles"
		if role == "rider" {
			if in.DisplayName != nil {
				v, err := CheckLen("displayName", *in.DisplayName, 2, 80, "El nombre")
				if err != nil {
					return err
				}
				set["display_name"] = v
			}
			if in.Label != nil {
				if *in.Label != "ciclista" && *in.Label != "mecanico" {
					return httpx.InvalidField("label", "Elige Ciclista o Mecánico.")
				}
				set["label"] = *in.Label
			}
		} else if role == "shop" {
			table = "shop_profiles"
			if in.BusinessName != nil {
				v, err := CheckLen("businessName", *in.BusinessName, 2, 120, "La razón social")
				if err != nil {
					return err
				}
				set["business_name"] = v
			}
			if in.Address != nil {
				v, err := CheckLen("address", *in.Address, 5, 200, "La dirección")
				if err != nil {
					return err
				}
				set["address"] = v
			}
		} else {
			return nil
		}
		if in.Phone != nil {
			p, ok := NormalizePhone(*in.Phone)
			if !ok {
				return httpx.InvalidField("phone", "Escribe un teléfono de 10 dígitos.")
			}
			set["phone"] = p
		}
		return tx.Table(table).Where("user_id = ?", userID).Updates(set).Error
	})
	if err != nil {
		return err
	}
	s.InvalidateProfile(ctx, userID)
	s.Cache.Bump(ctx, "search:v")
	return nil
}

// UpdatePhoto guarda la foto de perfil (o el logotipo de una tienda) y borra la anterior.
func (s *Service) UpdatePhoto(ctx context.Context, userID uuid.UUID, role string, file io.Reader) error {
	name, _, err := s.Store.Save(file)
	if err != nil {
		return ImageError("photo", err)
	}
	table, col := "rider_profiles", "photo_path"
	if role == "shop" {
		table, col = "shop_profiles", "logo_path"
	}
	var old *string
	s.DB.WithContext(ctx).Table(table).Select(col).Where("user_id = ?", userID).Scan(&old)
	if err := s.DB.WithContext(ctx).Exec(fmt.Sprintf("UPDATE %s SET %s = ?, updated_at = now() WHERE user_id = ?", table, col), name, userID).Error; err != nil {
		s.Store.Delete(name)
		return err
	}
	if old != nil {
		s.Store.Delete(*old)
	}
	s.InvalidateProfile(ctx, userID)
	return nil
}

// ImageError traduce los errores de storage a errores de validación en es-MX.
func ImageError(field string, err error) error {
	switch {
	case errors.Is(err, storage.ErrTooLarge):
		return httpx.InvalidField(field, "La imagen pesa más de 5 MB.")
	case errors.Is(err, storage.ErrInvalidImage):
		return httpx.InvalidField(field, "El archivo debe ser una imagen JPG, PNG o WebP.")
	}
	return err
}
