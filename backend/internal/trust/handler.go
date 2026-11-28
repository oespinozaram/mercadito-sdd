package trust

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(session, admin *gin.RouterGroup) {
	session.GET("/me/unlock-status", httpx.RequireRider(), h.unlockStatus)
	admin.POST("/users/:id/unlock", h.adminUnlock)
	session.POST("/users/:id/endorsement", h.endorse)
	session.DELETE("/users/:id/endorsement", httpx.RequireRider(), h.withdraw)
	session.GET("/users/:id/endorsement", h.viewer)
}

func (h *Handler) unlockStatus(c *gin.Context) {
	info, err := h.Svc.Info(c.Request.Context(), httpx.Current(c).ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, info)
}

func (h *Handler) adminUnlock(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	var in struct {
		Action string `json:"action"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.AdminSetUnlock(c.Request.Context(), id, in.Action); err != nil {
		httpx.Fail(c, err)
		return
	}
	info, err := h.Svc.Info(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, info)
}
