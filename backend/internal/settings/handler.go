package settings

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

// Register monta /payment-info (sesión) y /admin/settings (administrador).
func (h *Handler) Register(session, admin *gin.RouterGroup) {
	session.GET("/payment-info", h.paymentInfo)
	admin.GET("/settings", h.get)
	admin.PUT("/settings", h.put)
}

func (h *Handler) paymentInfo(c *gin.Context) {
	st, err := h.Svc.Get(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"listingPromoPriceCents":     st.ListingPromoPriceCents,
		"shopPromoMonthlyPriceCents": st.ShopPromoMonthlyPriceCents,
		"paymentInstructions":        st.PaymentInstructions,
	})
}

func (h *Handler) get(c *gin.Context) {
	st, err := h.Svc.Get(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}

func (h *Handler) put(c *gin.Context) {
	var in Settings
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	st, err := h.Svc.Update(c.Request.Context(), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, st)
}
