package ratings

import "github.com/google/uuid"

type Rating struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ListingID uuid.UUID
	RaterID   uuid.UUID
	RateeID   uuid.UUID
	Stars     int16
	Comment   *string
}
