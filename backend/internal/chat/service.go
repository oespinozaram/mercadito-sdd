// Package chat: conversaciones privadas comprador↔vendedor con historial inalterable (FR-030 a FR-036).
package chat

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/users"
	"gorm.io/gorm"
)

type Service struct {
	DB    *gorm.DB
	Clock clock.Clock
	Hub   realtime.Notifier
	Users *users.Service
}

type MessageView struct {
	ID             uuid.UUID `json:"id"`
	ConversationID uuid.UUID `json:"conversationId"`
	SenderID       uuid.UUID `json:"senderId"`
	Body           string    `json:"body"`
	CreatedAt      time.Time `json:"createdAt"`
}

type ListingRef struct {
	ID         uuid.UUID `json:"id"`
	Title      string    `json:"title"`
	PriceCents int64     `json:"priceCents"`
	ThumbURL   string    `json:"thumbUrl"`
	Status     string    `json:"status"`
}

type ConvView struct {
	ID          uuid.UUID         `json:"id"`
	Listing     ListingRef        `json:"listing"`
	Counterpart *users.PublicUser `json:"counterpart"`
	LastMessage *MessageView      `json:"lastMessage,omitempty"`
	Unread      bool              `json:"unread"`
	ReadOnly    bool              `json:"readOnly"`
}

type convRow struct {
	ID         uuid.UUID
	ListingID  uuid.UUID
	BuyerID    uuid.UUID
	SellerID   uuid.UUID
	Title      string
	PriceCents int64
	Status     string
	Thumb      *string
	LastID     *uuid.UUID
	LastSender *uuid.UUID
	LastBody   *string
	LastAt     *time.Time
	Unread     bool
}

func (s *Service) convSelect() string {
	return `SELECT c.id, c.listing_id, c.buyer_id, l.seller_id, l.title, l.price_cents, l.status::text AS status,
		(SELECT p.thumb_path FROM listing_photos p WHERE p.listing_id = l.id ORDER BY p.position LIMIT 1) AS thumb,
		lm.id AS last_id, lm.sender_id AS last_sender, lm.body AS last_body, lm.created_at AS last_at,
		EXISTS (SELECT 1 FROM messages m WHERE m.conversation_id = c.id AND m.sender_id <> @me AND
			(CASE WHEN c.buyer_id = @me THEN c.buyer_last_read_at ELSE c.seller_last_read_at END IS NULL
			 OR m.created_at > CASE WHEN c.buyer_id = @me THEN c.buyer_last_read_at ELSE c.seller_last_read_at END)) AS unread
		FROM conversations c JOIN listings l ON l.id = c.listing_id
		LEFT JOIN LATERAL (SELECT id, sender_id, body, created_at FROM messages WHERE conversation_id = c.id ORDER BY id DESC LIMIT 1) lm ON true `
}

func (s *Service) view(ctx context.Context, r convRow, me uuid.UUID) ConvView {
	other := r.BuyerID
	if me == r.BuyerID {
		other = r.SellerID
	}
	v := ConvView{ID: r.ID, Unread: r.Unread, ReadOnly: r.Status == "sold" || r.Status == "closed",
		Listing: ListingRef{ID: r.ListingID, Title: r.Title, PriceCents: r.PriceCents, Status: r.Status}}
	if r.Thumb != nil {
		v.Listing.ThumbURL = storage.URL(*r.Thumb)
	}
	if pu, err := s.Users.PublicProfile(ctx, other); err == nil {
		v.Counterpart = pu
	} else {
		v.Counterpart = &users.PublicUser{ID: other, DisplayName: "Usuario"}
	}
	if r.LastID != nil {
		v.LastMessage = &MessageView{ID: *r.LastID, ConversationID: r.ID, SenderID: *r.LastSender, Body: *r.LastBody, CreatedAt: *r.LastAt}
	}
	return v
}

func (s *Service) participantRow(ctx context.Context, convID uuid.UUID, me uuid.UUID) (*convRow, error) {
	var r convRow
	res := s.DB.WithContext(ctx).Raw(s.convSelect()+`WHERE c.id = @id AND (c.buyer_id = @me OR l.seller_id = @me)`,
		map[string]any{"id": convID, "me": me}).Scan(&r)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, httpx.Err("NOT_FOUND")
	}
	return &r, nil
}

// StartOrGet devuelve la conversación del comprador sobre una publicación, creándola si no existe (FR-031).
func (s *Service) StartOrGet(ctx context.Context, p *httpx.Principal, listingID uuid.UUID) (*ConvView, bool, error) {
	var l struct {
		SellerID uuid.UUID
		Status   string
		Hidden   bool
	}
	res := s.DB.WithContext(ctx).Raw(`SELECT seller_id, status::text AS status, moderation_hidden AS hidden FROM listings WHERE id = ?`, listingID).Scan(&l)
	if res.Error != nil {
		return nil, false, res.Error
	}
	if res.RowsAffected == 0 || l.Hidden {
		return nil, false, httpx.Err("NOT_FOUND")
	}
	if l.SellerID == p.ID {
		return nil, false, httpx.Err("CANNOT_CHAT_OWN_LISTING")
	}
	var existing struct{ ID uuid.UUID }
	found := s.DB.WithContext(ctx).Raw(`SELECT id FROM conversations WHERE listing_id = ? AND buyer_id = ?`, listingID, p.ID).Scan(&existing).RowsAffected > 0
	created := false
	if !found {
		if l.Status != "active" {
			return nil, false, httpx.Err("LISTING_NOT_ACTIVE")
		}
		now := s.Clock.Now()
		if err := s.DB.WithContext(ctx).Exec(`INSERT INTO conversations (listing_id, buyer_id, created_at) VALUES (?, ?, ?)
			ON CONFLICT (listing_id, buyer_id) DO NOTHING`, listingID, p.ID, now).Error; err != nil {
			return nil, false, err
		}
		if err := s.DB.WithContext(ctx).Raw(`SELECT id FROM conversations WHERE listing_id = ? AND buyer_id = ?`, listingID, p.ID).Scan(&existing).Error; err != nil {
			return nil, false, err
		}
		created = true
	}
	r, err := s.participantRow(ctx, existing.ID, p.ID)
	if err != nil {
		return nil, false, err
	}
	v := s.view(ctx, *r, p.ID)
	return &v, created, nil
}

// ListMine lista las conversaciones del usuario, opcionalmente de una sola publicación (FR-033).
func (s *Service) ListMine(ctx context.Context, p *httpx.Principal, listingID *uuid.UUID) ([]ConvView, error) {
	q := s.convSelect() + `WHERE (c.buyer_id = @me OR l.seller_id = @me)`
	args := map[string]any{"me": p.ID}
	if listingID != nil {
		q += ` AND c.listing_id = @listing`
		args["listing"] = *listingID
	}
	q += ` ORDER BY coalesce(lm.created_at, c.created_at) DESC`
	var rows []convRow
	if err := s.DB.WithContext(ctx).Raw(q, args).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]ConvView, 0, len(rows))
	for _, r := range rows {
		out = append(out, s.view(ctx, r, p.ID))
	}
	return out, nil
}

// Get devuelve una conversación solo a sus participantes.
func (s *Service) Get(ctx context.Context, p *httpx.Principal, id uuid.UUID) (*ConvView, error) {
	r, err := s.participantRow(ctx, id, p.ID)
	if err != nil {
		return nil, err
	}
	v := s.view(ctx, *r, p.ID)
	return &v, nil
}

func (s *Service) messages(ctx context.Context, convID uuid.UUID, before *uuid.UUID, limit int) ([]MessageView, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	q := `SELECT id, conversation_id, sender_id, body, created_at FROM messages WHERE conversation_id = @c`
	args := map[string]any{"c": convID, "n": limit}
	if before != nil {
		q += ` AND id < @before`
		args["before"] = *before
	}
	var rows []MessageView
	if err := s.DB.WithContext(ctx).Raw(q+` ORDER BY id DESC LIMIT @n`, args).Scan(&rows).Error; err != nil {
		return nil, err
	}
	for i, j := 0, len(rows)-1; i < j; i, j = i+1, j-1 {
		rows[i], rows[j] = rows[j], rows[i]
	}
	if rows == nil {
		rows = []MessageView{}
	}
	return rows, nil
}

// Messages devuelve el historial (más antiguo primero) solo a los participantes.
func (s *Service) Messages(ctx context.Context, p *httpx.Principal, convID uuid.UUID, before *uuid.UUID, limit int) ([]MessageView, error) {
	if _, err := s.participantRow(ctx, convID, p.ID); err != nil {
		return nil, err
	}
	return s.messages(ctx, convID, before, limit)
}

// AdminMessages permite al administrador leer cualquier conversación por seguridad (FR-016).
func (s *Service) AdminMessages(ctx context.Context, convID uuid.UUID) ([]MessageView, error) {
	var n int64
	s.DB.WithContext(ctx).Table("conversations").Where("id = ?", convID).Count(&n)
	if n == 0 {
		return nil, httpx.Err("NOT_FOUND")
	}
	return s.messages(ctx, convID, nil, 100)
}

// UnreadCount cuenta las conversaciones con mensajes sin leer (FR-036).
func (s *Service) UnreadCount(ctx context.Context, me uuid.UUID) (int, error) {
	var n int
	err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM (`+s.convSelect()+`WHERE (c.buyer_id = @me OR l.seller_id = @me)) x WHERE x.unread`,
		map[string]any{"me": me}).Scan(&n).Error
	return n, err
}

func (s *Service) pushUnread(ctx context.Context, userID uuid.UUID) {
	if n, err := s.UnreadCount(ctx, userID); err == nil {
		s.Hub.SendToUser(userID, "unread.updated", map[string]any{"conversationsWithUnread": n})
	}
}

// Send guarda el mensaje y avisa por WebSocket. Los mensajes no se editan ni se borran (FR-034).
func (s *Service) Send(ctx context.Context, p *httpx.Principal, convID uuid.UUID, body string) (*MessageView, error) {
	r, err := s.participantRow(ctx, convID, p.ID)
	if err != nil {
		return nil, err
	}
	if r.Status != "active" && r.Status != "reserved" {
		return nil, httpx.Err("CONVERSATION_READ_ONLY")
	}
	body = strings.TrimSpace(body)
	if n := utf8.RuneCountInString(body); n < 1 || n > 2000 {
		return nil, httpx.InvalidField("body", "El mensaje debe tener de 1 a 2,000 caracteres.")
	}
	now := s.Clock.Now()
	m := Message{ConversationID: convID, SenderID: p.ID, Body: body, CreatedAt: now}
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&m).Error; err != nil {
			return err
		}
		col := "seller_last_read_at"
		if p.ID == r.BuyerID {
			col = "buyer_last_read_at"
		}
		return tx.Exec(`UPDATE conversations SET last_message_at = ?, `+col+` = ?, updated_at = now() WHERE id = ?`, now, now, convID).Error
	})
	if err != nil {
		return nil, err
	}
	mv := MessageView{ID: m.ID, ConversationID: convID, SenderID: p.ID, Body: body, CreatedAt: now}
	other := r.BuyerID
	if p.ID == r.BuyerID {
		other = r.SellerID
	}
	ev := map[string]any{"message": mv, "listingId": r.ListingID}
	s.Hub.SendToUser(other, "message.new", ev)
	s.Hub.SendToUser(p.ID, "message.new", ev)
	s.pushUnread(ctx, other)
	return &mv, nil
}

// MarkRead marca la conversación como leída para quien la abre (FR-036).
func (s *Service) MarkRead(ctx context.Context, p *httpx.Principal, convID uuid.UUID) error {
	r, err := s.participantRow(ctx, convID, p.ID)
	if err != nil {
		return err
	}
	col := "seller_last_read_at"
	if p.ID == r.BuyerID {
		col = "buyer_last_read_at"
	}
	if err := s.DB.WithContext(ctx).Exec(`UPDATE conversations SET `+col+` = ? WHERE id = ?`, s.Clock.Now(), convID).Error; err != nil {
		return err
	}
	s.pushUnread(ctx, p.ID)
	return nil
}
