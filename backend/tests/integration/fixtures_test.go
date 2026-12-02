package integration

import (
	"context"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

// CreateListing publica una pieza por la API con 2 fotos y devuelve su id.
func (e *Env) CreateListing(c *Client, title string, priceCents int64) string {
	e.T.Helper()
	code, m := c.Multipart("POST", "/listings", map[string]string{
		"title": title, "description": "Descripción larga de la pieza " + title,
		"category": "componente", "condition": "usado", "priceCents": strconv.FormatInt(priceCents, 10),
	}, map[string][][]byte{"photos": {Jpeg(), Jpeg()}})
	require.Equal(e.T, 201, code, "crear %q: %v", title, m)
	return m["id"].(string)
}

// CreateShop registra una tienda por la API, con el correo ya verificado (queda en revisión).
func (e *Env) CreateShop(name string, zoneID int) *Client {
	c := e.CreateUnverifiedShop(name, zoneID)
	e.MarkVerified(c)
	return c
}

// CreateUnverifiedShop registra una tienda por la API (queda en revisión y sin verificar).
func (e *Env) CreateUnverifiedShop(name string, zoneID int) *Client {
	c := e.NewClient()
	code, m := c.Multipart("POST", "/auth/register/shop", map[string]string{
		"email": slug(name) + "@tienda.mx", "password": "clave-segura-1", "businessName": name,
		"address": "Av. México 123, Centro", "phone": "3119876543", "zoneId": strconv.Itoa(zoneID),
	}, map[string][][]byte{"logo": {Jpeg()}})
	require.Equal(e.T, 201, code, "registro tienda %s: %v", name, m)
	c.ID = uuid.MustParse(m["id"].(string))
	return c
}

func (e *Env) ApproveShop(c *Client) {
	require.NoError(e.T, e.DB.Exec(`UPDATE users SET status='active' WHERE id=?`, c.ID).Error)
}

// BumpSearch simula que venció el TTL de 60 s de la caché de búsqueda.
func (e *Env) BumpSearch() { e.Cache.Bump(context.Background(), "search:v") }

// AddConversation inserta una conversación directa (para pruebas que no ejercitan el chat).
func (e *Env) AddConversation(listingID string, buyer *Client) string {
	var id string
	require.NoError(e.T, e.DB.Raw(`INSERT INTO conversations (listing_id, buyer_id) VALUES (?, ?) RETURNING id::text`, listingID, buyer.ID).Scan(&id).Error)
	return id
}

func (e *Env) Advance(d time.Duration) { e.Clock.Advance(d) }

func ids(items []any) []string {
	out := []string{}
	for _, it := range items {
		out = append(out, it.(map[string]any)["title"].(string))
	}
	return out
}
