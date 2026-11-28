package reports

import (
	"time"

	"github.com/google/uuid"
)

type Report struct {
	ID              uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ReporterID      uuid.UUID
	TargetType      string
	TargetListingID *uuid.UUID
	TargetUserID    *uuid.UUID
	Reason          string
	Status          string
	Resolution      *string
	ResolvedBy      *uuid.UUID
	ResolvedAt      *time.Time
	CreatedAt       time.Time
}
