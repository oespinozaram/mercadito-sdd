package promotions

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(public, session, admin *gin.RouterGroup) {
	session.POST("/listings/:id/promotion-requests", h.requestListing)
	session.POST("/shop/promotions", httpx.RequireApprovedIfShop(), h.requestShop)
	session.GET("/me/promotions", h.mine)
	public.GET("/shops/:id/promotions", httpx.RequireVerified(), h.forShop)
	admin.GET("/promotions", h.adminList)
	admin.POST("/promotions/:type/:id/activate", h.review(true))
	admin.POST("/promotions/:type/:id/reject", h.review(false))
}

func parseID(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) requestListing(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	r, err := h.Svc.RequestListing(c.Request.Context(), httpx.Current(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (h *Handler) requestShop(c *gin.Context) {
	months, _ := strconv.Atoi(c.PostForm("months"))
	in := ShopInput{Title: c.PostForm("title"), Description: c.PostForm("description"), Keywords: c.PostForm("keywords"), Months: months}
	if fh, err := c.FormFile("image"); err == nil {
		f, err := fh.Open()
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		defer f.Close()
		in.Image = f
	}
	r, err := h.Svc.RequestShop(c.Request.Context(), httpx.Current(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, r)
}

func (h *Handler) mine(c *gin.Context) {
	items, err := h.Svc.Mine(c.Request.Context(), httpx.Current(c).ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) forShop(c *gin.Context) {
	id, ok := parseID(c, "id")
	if !ok {
		return
	}
	cards, err := h.Svc.ForShop(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}

func (h *Handler) adminList(c *gin.Context) {
	items, err := h.Svc.AdminList(c.Request.Context(), c.Query("type"), c.Query("status"))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, items)
}

func (h *Handler) review(activate bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseID(c, "id")
		if !ok {
			return
		}
		var err error
		if activate {
			err = h.Svc.Activate(c.Request.Context(), httpx.Current(c).ID, c.Param("type"), id)
		} else {
			err = h.Svc.Reject(c.Request.Context(), httpx.Current(c).ID, c.Param("type"), id)
		}
		if err != nil {
			httpx.Fail(c, err)
			return
		}
		httpx.NoContent(c)
	}
}
