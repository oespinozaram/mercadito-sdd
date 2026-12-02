package users

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	Email        string
	PasswordHash string
	Role         string
	Status       string
	ZoneID       *int
	UnlockStatus string
	// EmailVerifiedAt es NULL mientras el correo no se verifica (spec 003, FR-005).
	EmailVerifiedAt *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

type RiderProfile struct {
	UserID      uuid.UUID `gorm:"type:uuid;primaryKey"`
	DisplayName string
	Label       string
	Phone       string
	PhotoPath   *string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ShopProfile struct {
	UserID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	BusinessName string
	Address      string
	Phone        string
	LogoPath     *string
	ReviewedBy   *uuid.UUID
	ReviewedAt   *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Session struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	UserID    uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
}

type PasswordResetToken struct {
	ID        uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	UserID    uuid.UUID
	TokenHash []byte
	ExpiresAt time.Time
	UsedAt    *time.Time
}
