package listings

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
)

type Handler struct{ Svc *Service }

func (h *Handler) Register(public, session *gin.RouterGroup) {
	public.GET("/listings", h.search)
	public.GET("/listings/:id", h.get)
	public.GET("/users/:id/history", httpx.RequireVerified(), h.history)
	session.POST("/listings", h.create)
	session.PATCH("/listings/:id", h.update)
	session.POST("/listings/:id/photos", h.addPhotos)
	session.DELETE("/listings/:id/photos/:photoId", h.removePhoto)
	session.DELETE("/listings/:id", h.delete)
	session.POST("/listings/:id/reserve", h.lifecycle("reserve"))
	session.POST("/listings/:id/reactivate", h.lifecycle("reactivate"))
	session.POST("/listings/:id/sell", h.sell)
	session.POST("/listings/:id/close", h.lifecycle("close"))
	session.GET("/me/listings", h.mine)
}

func listingID(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return uuid.Nil, false
	}
	return id, true
}

// files abre todos los archivos de un campo multipart; la función de cierre debe llamarse al terminar.
func files(c *gin.Context, field string) ([]io.Reader, func(), error) {
	form, err := c.MultipartForm()
	if err != nil {
		return nil, func() {}, nil
	}
	var rs []io.Reader
	var closers []io.Closer
	for _, fh := range form.File[field] {
		f, err := fh.Open()
		if err != nil {
			return nil, func() {}, err
		}
		rs = append(rs, f)
		closers = append(closers, f)
	}
	return rs, func() {
		for _, cl := range closers {
			cl.Close()
		}
	}, nil
}

func (h *Handler) create(c *gin.Context) {
	p := httpx.Current(c)
	price, _ := strconv.ParseInt(c.PostForm("priceCents"), 10, 64)
	photos, closeAll, err := files(c, "photos")
	defer closeAll()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := h.Svc.Create(c.Request.Context(), p, CreateInput{
		Title: c.PostForm("title"), Description: c.PostForm("description"), Category: c.PostForm("category"),
		Condition: c.PostForm("condition"), PriceCents: price, Photos: photos,
	})
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, d)
}

func (h *Handler) get(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	d, err := h.Svc.Get(c.Request.Context(), id, httpx.Current(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) update(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	var in UpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		httpx.Fail(c, httpx.Err("VALIDATION"))
		return
	}
	d, err := h.Svc.Update(c.Request.Context(), id, httpx.Current(c), in)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) addPhotos(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	photos, closeAll, err := files(c, "photos")
	defer closeAll()
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	d, err := h.Svc.AddPhotos(c.Request.Context(), id, httpx.Current(c), photos)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) removePhoto(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	photoID, err := uuid.Parse(c.Param("photoId"))
	if err != nil {
		httpx.Fail(c, httpx.Err("NOT_FOUND"))
		return
	}
	d, err := h.Svc.RemovePhoto(c.Request.Context(), id, photoID, httpx.Current(c))
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, d)
}

func (h *Handler) delete(c *gin.Context) {
	id, ok := listingID(c)
	if !ok {
		return
	}
	if err := h.Svc.Delete(c.Request.Context(), id, httpx.Current(c)); err != nil {
		httpx.Fail(c, err)
		return
	}
	httpx.NoContent(c)
}

func (h *Handler) mine(c *gin.Context) {
	var statuses []string
	if q := c.Query("status"); q != "" {
		statuses = strings.Split(q, ",")
	}
	cards, err := h.Svc.Mine(c.Request.Context(), httpx.Current(c), statuses)
	if err != nil {
		httpx.Fail(c, err)
		return
	}
	c.JSON(http.StatusOK, cards)
}
