package listings

import (
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/textnorm"
)

const pageSize = 20

type SearchResult struct {
	Items          []Card `json:"items"`
	Page           int    `json:"page"`
	PageSize       int    `json:"pageSize"`
	Total          int    `json:"total"`
	ShopPromotions any    `json:"shopPromotions"`
}

// ShopPromoFinder lo implementa el paquete de promociones (FR-044); se inyecta para no acoplar paquetes.
type ShopPromoFinder func(ctx context.Context, words []string, zoneIDs []int) (any, error)

// Search lista publicaciones activas de las zonas elegidas (FR-023 a FR-028).
// Sin zonas, lista las de todas (visitante, spec 003 FR-012).
// Orden: promocionadas vigentes primero y luego de la más reciente a la más antigua.
func (s *Service) Search(ctx context.Context, zoneIDs []int, q string, page int) (*SearchResult, error) {
	words := textnorm.Words(q)
	sort.Ints(zoneIDs)
	zs := make([]string, len(zoneIDs))
	for i, z := range zoneIDs {
		zs[i] = strconv.Itoa(z)
	}
	sum := sha1.Sum([]byte(strings.Join(words, " ") + "|" + strings.Join(zs, ",") + "|" + strconv.Itoa(page)))
	key := fmt.Sprintf("search:%s:%s", s.Cache.Version(ctx, searchVersionKey), hex.EncodeToString(sum[:]))

	return cache.GetOrSetJSON(ctx, s.Cache, key, 60*time.Second, func() (*SearchResult, error) {
		where := `l.status = 'active' AND NOT l.moderation_hidden AND u.status = 'active'`
		args := map[string]any{"now": s.Clock.Now(), "limit": pageSize, "offset": (page - 1) * pageSize}
		if len(zoneIDs) > 0 {
			where += ` AND l.zone_id IN @zones`
			args["zones"] = zoneIDs
		}
		for i, w := range words {
			name := fmt.Sprintf("w%d", i)
			where += ` AND l.search_text LIKE @` + name
			args[name] = "%" + w + "%"
		}
		var rows []cardRow
		err := s.DB.WithContext(ctx).Raw(`SELECT l.id, l.title, l.price_cents, l.zone_id, z.name AS zone_name, l.published_at,
			(SELECT p.thumb_path FROM listing_photos p WHERE p.listing_id = l.id ORDER BY p.position LIMIT 1) AS thumb,
			EXISTS (SELECT 1 FROM listing_promotions lp WHERE lp.listing_id = l.id AND lp.status = 'active' AND lp.ends_at > @now) AS is_promoted,
			l.status::text AS status, l.moderation_hidden AS hidden, count(*) OVER() AS total
			FROM listings l JOIN zones z ON z.id = l.zone_id JOIN users u ON u.id = l.seller_id
			WHERE `+where+` ORDER BY is_promoted DESC, l.published_at DESC LIMIT @limit OFFSET @offset`, args).Scan(&rows).Error
		if err != nil {
			return nil, err
		}
		res := &SearchResult{Items: make([]Card, 0, len(rows)), Page: page, PageSize: pageSize, ShopPromotions: []any{}}
		for _, r := range rows {
			res.Items = append(res.Items, r.card(false))
			res.Total = r.Total
		}
		if len(rows) == 0 && page > 1 {
			// Una página fuera de rango: informa el total real.
			// Sin zonas ni palabras la condición no tiene parámetros con nombre, y GORM no admite sobrantes.
			var vals []any
			if len(zoneIDs) > 0 || len(words) > 0 {
				vals = []any{args}
			}
			if err := s.DB.WithContext(ctx).Raw(`SELECT count(*) FROM listings l JOIN users u ON u.id = l.seller_id WHERE `+where, vals...).Scan(&res.Total).Error; err != nil {
				return nil, err
			}
		}
		if s.ShopPromos != nil && len(words) > 0 {
			promos, err := s.ShopPromos(ctx, words, zoneIDs)
			if err != nil {
				return nil, err
			}
			res.ShopPromotions = promos
		}
		return res, nil
	})
}

// search exige sesión con correo verificado para buscar o elegir zonas. Los demás solo ven el
// listado: una cuenta sin verificar, el de su zona y las vecinas; el visitante, el de todas las zonas
// (spec 003, FR-012 y FR-013).
func (h *Handler) search(c *gin.Context) {
	p := httpx.Current(c)
	if p == nil || !p.EmailVerified {
		h.browse(c, p)
		return
	}
	var zoneIDs []int
	for _, part := range strings.Split(c.Query("zones"), ",") {
		if part = strings.TrimSpace(part); part == "" {
			continue
		}
		id, err := strconv.Atoi(part)
		if err != nil {
			httpx.Fail(c, httpx.InvalidField("zones", "Las zonas no son válidas."))
			return
		}
		zoneIDs = append(zoneIDs, id)
	}
	if len(zoneIDs) == 0 {
		httpx.Fail(c, httpx.InvalidField("zones", "Elige al menos una zona."))
		return
	}
	h.respondSearch(c, zoneIDs, c.Query("q"))
}

// browse es el listado sin buscar ni filtrar.
func (h *Handler) browse(c *gin.Context, p *httpx.Principal) {
	if strings.TrimSpace(c.Query("q")) != "" || strings.TrimSpace(c.Query("zones")) != "" {
		if p == nil {
			httpx.Fail(c, httpx.Err("AUTH_REQUIRED"))
		} else {
			httpx.Fail(c, httpx.Err("EMAIL_NOT_VERIFIED"))
		}
		return
	}
	var zoneIDs []int
	if p != nil {
		var err error
		if zoneIDs, err = h.Svc.Zones.WithNeighbors(c.Request.Context(), p.ZoneID); err != nil {
			httpx.Fail(c, err)
			return
		}
	}
	h.respondSearch(c, zoneIDs, "")
}

func (h *Handler) respondSearch(c *gin.Context, zoneIDs []int, q string) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	res, err := h.Svc.Search(c.Request.Context(), zoneIDs, q, page)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, res)
}
