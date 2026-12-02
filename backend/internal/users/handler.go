package users

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(public, session *gin.RouterGroup) {
	public.GET("/users/:id", httpx.RequireVerified(), h.public)
	session.PATCH("/me/profile", h.update)
	session.PUT("/me/photo", h.photo)
}

func (h *Handler) public(c *gin.Context) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	pu, err := h.Svc.PublicProfile(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, pu)
}

func (h *Handler) update(c *gin.Context) {
	p := httpx.Current(c)
	var in ProfileInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	if err := h.Svc.UpdateProfile(c.Request.Context(), p.ID, p.Role, in); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.me(c, p.ID)
}

func (h *Handler) photo(c *gin.Context) {
	p := httpx.Current(c)
	fh, err := c.FormFile("photo")
	if err != nil {
		httpx.Fail(c, httpx.InvalidField("photo", "Elige una imagen."))
		return
	}
	f, err := fh.Open()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	defer f.Close()
	if err := h.Svc.UpdatePhoto(c.Request.Context(), p.ID, p.Role, f); err != nil {
		httpx.Fail(c, err)
		return
	}
	h.me(c, p.ID)
}

func (h *Handler) me(c *gin.Context, id uuid.UUID) {
	m, err := h.Svc.Me(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, m)
}
