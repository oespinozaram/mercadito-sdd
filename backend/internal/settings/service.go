// Package settings guarda la configuración global editable por el administrador (FR-050).
package settings

import (
	"context"
	"time"

	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"gorm.io/gorm"
)

const cacheKey = "settings"

type Service struct {
	DB    *gorm.DB
	Cache *cache.Cache
}

func (s *Service) Get(ctx context.Context) (Settings, error) {
	return cache.GetOrSetJSON(ctx, s.Cache, cacheKey, 24*time.Hour, func() (Settings, error) {
		var st Settings
		err := s.DB.WithContext(ctx).First(&st, 1).Error
		return st, err
	})
}

// Update valida y guarda; el nuevo valor aplica desde ese momento.
func (s *Service) Update(ctx context.Context, in Settings) (Settings, error) {
	f := map[string]string{}
	if in.MinEndorsements < 1 || in.MinEndorsements > 20 {
		f["minEndorsements"] = "Debe ser un número de 1 a 20."
	}
	if in.ListingPromoPriceCents < 0 {
		f["listingPromoPriceCents"] = "El precio no puede ser negativo."
	}
	if in.ShopPromoMonthlyPriceCents < 0 {
		f["shopPromoMonthlyPriceCents"] = "El precio no puede ser negativo."
	}
	if len(in.PaymentInstructions) < 10 {
		f["paymentInstructions"] = "Escribe las instrucciones de pago."
	}
	if len(f) > 0 {
		return Settings{}, httpx.Invalid(f)
	}
	in.ID = 1
	if err := s.DB.WithContext(ctx).Save(&in).Error; err != nil {
		return Settings{}, err
	}
	s.Cache.Delete(ctx, cacheKey)
	return in, nil
}
