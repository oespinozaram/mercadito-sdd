package chat

import (
	"time"

	"github.com/google/uuid"
)

type Conversation struct {
	ID               uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ListingID        uuid.UUID
	BuyerID          uuid.UUID
	LastMessageAt    *time.Time
	BuyerLastReadAt  *time.Time
	SellerLastReadAt *time.Time
}

type Message struct {
	ID             uuid.UUID `gorm:"type:uuid;default:uuidv7();primaryKey"`
	ConversationID uuid.UUID
	SenderID       uuid.UUID
	Body           string
	CreatedAt      time.Time
}
