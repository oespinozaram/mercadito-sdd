package promotions

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type ListingPromotion struct {
	ID          uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ListingID   uuid.UUID
	PriceCents  int64
	Status      string
	ActivatedAt *time.Time
	EndsAt      *time.Time
	ReviewedBy  *uuid.UUID
	CreatedAt   time.Time
}

type ShopPromotion struct {
	ID             uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ShopID         uuid.UUID
	Title          string
	Description    string
	ImagePath      string
	Keywords       pq.StringArray `gorm:"type:text[]"`
	Months         int16
	UnitPriceCents int64
	TotalCents     int64
	Status         string
	ActivatedAt    *time.Time
	EndsAt         *time.Time
	ReviewedBy     *uuid.UUID
	CreatedAt      time.Time
}
