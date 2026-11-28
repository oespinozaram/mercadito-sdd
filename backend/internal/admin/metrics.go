package admin

import (
	"context"
	"math"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Metrics struct {
	SoldCount                   int     `json:"soldCount"`
	SoldWithRatingCount         int     `json:"soldWithRatingCount"`
	RatedSalesWithConfirmedFrau int     `json:"ratedSalesWithConfirmedFraud"`
	RatedSalesFraudPct          float64 `json:"ratedSalesFraudPct"`
	ConfirmedFraudReports       int     `json:"confirmedFraudReports"`
}

// Metrics mide el éxito del negocio (SC-009, SC-010) en un rango de fechas opcional.
func (s *Service) Metrics(ctx context.Context, from, to *time.Time) (*Metrics, error) {
	lo, hi := time.Unix(0, 0).UTC(), time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)
	if from != nil {
		lo = *from
	}
	if to != nil {
		hi = *to
	}
	args := map[string]any{"lo": lo, "hi": hi}
	var m Metrics
	err := s.DB.WithContext(ctx).Raw(`
		WITH sold AS (
			SELECT l.* FROM listings l WHERE l.status = 'sold'
			AND l.closed_at >= @lo AND l.closed_at < @hi
		), rated AS (
			SELECT s.* FROM sold s WHERE EXISTS (SELECT 1 FROM ratings r WHERE r.listing_id = s.id)
		), fraud AS (
			SELECT r.* FROM rated r WHERE EXISTS (SELECT 1 FROM reports rp WHERE rp.resolution = 'confirmed_fraud' AND
				(rp.target_listing_id = r.id OR rp.target_user_id IN (r.seller_id, r.buyer_id)))
		)
		SELECT (SELECT count(*) FROM sold) AS sold_count, (SELECT count(*) FROM rated) AS sold_with_rating_count,
			(SELECT count(*) FROM fraud) AS rated_sales_with_confirmed_frau,
			(SELECT count(*) FROM reports WHERE resolution = 'confirmed_fraud'
				AND resolved_at >= @lo AND resolved_at < @hi) AS confirmed_fraud_reports`,
		args).Scan(&m).Error
	if err != nil {
		return nil, err
	}
	if m.SoldWithRatingCount > 0 {
		m.RatedSalesFraudPct = math.Round(float64(m.RatedSalesWithConfirmedFrau)*1000/float64(m.SoldWithRatingCount)) / 10
	}
	return &m, nil
}

func parseDate(s string) (*time.Time, error) {
	if s == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, httpx.InvalidField("from", "Usa el formato AAAA-MM-DD.")
	}
	return &t, nil
}

func (h *Handler) metrics(c *gin.Context) {
	from, err := parseDate(c.Query("from"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	to, err := parseDate(c.Query("to"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	if to != nil { // el día final es inclusivo
		t := to.Add(24 * time.Hour)
		to = &t
	}
	m, err := h.Svc.Metrics(c.Request.Context(), from, to)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, m)
}
