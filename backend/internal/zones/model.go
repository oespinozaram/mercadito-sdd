package zones

import "time"

type Zone struct {
	ID        int `gorm:"primaryKey"`
	Name      string
	Active    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

type ZoneNeighbor struct {
	ZoneID     int `gorm:"primaryKey"`
	NeighborID int `gorm:"primaryKey"`
}
