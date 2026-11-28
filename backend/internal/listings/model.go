package listings

import (
	"time"

	"github.com/google/uuid"
)

type Listing struct {
	ID               uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	SellerID         uuid.UUID
	ZoneID           int
	Title            string
	Description      string
	Category         string
	Condition        string
	PriceCents       int64
	Status           string
	ModerationHidden bool
	BuyerID          *uuid.UUID
	PublishedAt      time.Time
	ClosedAt         *time.Time
	SearchText       string `gorm:"->"` // columna generada: solo lectura
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

type ListingPhoto struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ListingID uuid.UUID
	Position  int16
	Path      string
	ThumbPath string
}
