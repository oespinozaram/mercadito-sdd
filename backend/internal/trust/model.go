package trust

import "github.com/google/uuid"

type Endorsement struct {
	EndorserID uuid.UUID `gorm:"type:uuid;primaryKey"`
	EndorseeID uuid.UUID `gorm:"type:uuid;primaryKey"`
}
