package chat

import (
	"net/http"
	"strconv"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	"github.com/mercadito-biker/backend/internal/platform/realtime"
)

type Handler struct {
	Svc *Service
	Hub *realtime.Hub
}

func (h *Handler) Register(session, admin *gin.RouterGroup) {
	chatOK := httpx.RequireApprovedIfShop()
	session.POST("/listings/:id/conversations", chatOK, h.start)
	session.GET("/conversations", h.list)
	session.GET("/conversations/:id", h.get)
	session.GET("/conversations/:id/messages", h.messages)
	session.POST("/conversations/:id/messages", chatOK, h.send)
	session.POST("/conversations/:id/read", h.read)
	session.GET("/me/unread-count", h.unread)
	admin.GET("/conversations/:id/messages", h.adminMessages)
}

func convID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return uuid.Nil, false
	}
	return id, true
}

func (h *Handler) start(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	v, created, err := h.Svc.StartOrGet(c.Request.Context(), httpx.Current(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	code := http.StatusOK
	if created {
		code = http.StatusCreated
	}
	c.JSON(code, v)
}

func (h *Handler) list(c *gin.Context) {
	var listing *uuid.UUID
	if q := c.Query("listingId"); q != "" {
		id, err := uuid.Parse(q)
		if err != nil {
			httpx.Fail(c, httpx.InvalidField("listingId", "La publicación no es válida."))
			return
		}
		listing = &id
	}
	vs, err := h.Svc.ListMine(c.Request.Context(), httpx.Current(c), listing)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, vs)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	v, err := h.Svc.Get(c.Request.Context(), httpx.Current(c), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (h *Handler) messages(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	var before *uuid.UUID
	if q := c.Query("before"); q != "" {
		b, err := uuid.Parse(q)
		if err != nil {
			httpx.Fail(c, httpx.InvalidField("before", "El cursor no es válido."))
			return
		}
		before = &b
	}
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	ms, err := h.Svc.Messages(c.Request.Context(), httpx.Current(c), id, before, limit)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, ms)
}

func (h *Handler) adminMessages(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	ms, err := h.Svc.AdminMessages(c.Request.Context(), id)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, ms)
}

func (h *Handler) send(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	var in struct {
		Body string `json:"body"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	m, err := h.Svc.Send(c.Request.Context(), httpx.Current(c), id, in.Body)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, m)
}

func (h *Handler) read(c *gin.Context) {
	id, ok := convID(c)
	if !ok {
		return
	}
	if err := h.Svc.MarkRead(c.Request.Context(), httpx.Current(c), id); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) unread(c *gin.Context) {
	n, err := h.Svc.UnreadCount(c.Request.Context(), httpx.Current(c).ID)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{"conversationsWithUnread": n})
}

// ServeWS abre el canal de tiempo real (solo servidor→cliente) para la sesión de la cookie.
func ServeWS(sessions *httpx.Sessions, hub *realtime.Hub) gin.HandlerFunc {
	return func(c *gin.Context) {
		p := sessions.Lookup(c)
		if p == nil {
			c.Status(http.StatusUnauthorized)
			return
		}
		if !p.EmailVerified {
			httpx.Fail(c, httpx.Err("EMAIL_NOT_VERIFIED"))
			return
		}
		ws, err := websocket.Accept(c.Writer, c.Request, nil) // verifica Origin: solo el propio dominio
		if err != nil {
			return
		}
		hub.Serve(c.Request.Context(), p.ID, ws)
	}
}
