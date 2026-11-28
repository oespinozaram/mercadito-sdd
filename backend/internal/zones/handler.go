package zones

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(public, admin *gin.RouterGroup) {
	public.GET("/zones", h.list)
	admin.GET("/zones", h.listAdmin)
	admin.POST("/zones", h.create)
	admin.PATCH("/zones/:id", h.update)
	admin.PUT("/zones/:id/neighbors", h.neighbors)
	admin.DELETE("/zones/:id", h.delete)
}

func zoneID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return 0, false
	}
	return id, true
}

func (h *Handler) list(c *gin.Context) {
	zs, err := h.Svc.List(c.Request.Context(), c.Query("forRegistration") == "true")
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, zs)
}

func (h *Handler) listAdmin(c *gin.Context) {
	zs, err := h.Svc.ListAdmin(c.Request.Context())
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, zs)
}

func (h *Handler) create(c *gin.Context) {
	var in struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	z, err := h.Svc.Create(c.Request.Context(), in.Name)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, z)
}

func (h *Handler) update(c *gin.Context) {
	id, ok := zoneID(c)
	if !ok {
		return
	}
	var in struct {
		Name   *string `json:"name"`
		Active *bool   `json:"active"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.Update(c.Request.Context(), id, in.Name, in.Active); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) neighbors(c *gin.Context) {
	id, ok := zoneID(c)
	if !ok {
		return
	}
	var in struct {
		NeighborIDs []int `json:"neighborIds"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.SetNeighbors(c.Request.Context(), id, in.NeighborIDs); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := zoneID(c)
	if !ok {
		return
	}
	if err := h.Svc.Delete(c.Request.Context(), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}
