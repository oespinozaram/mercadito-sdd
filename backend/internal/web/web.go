// Package web sirve el frontend compilado (go:embed), las fotos y el healthcheck.
package web

import (
	"context"
	"embed"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"gorm.io/gorm"
)

//go:embed all:dist
var distFS embed.FS

// SecurityHeaders agrega los encabezados básicos de seguridad (Principio V).
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		h := c.Writer.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		h.Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; connect-src 'self' ws: wss:; frame-ancestors 'none'")
		c.Next()
	}
}

// Register monta /healthz, /uploads y el frontend con fallback a index.html para la SPA.
func Register(r *gin.Engine, db *gorm.DB, ca *cache.Cache, uploadsDir string) {
	r.GET("/healthz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()
		dbState, cacheState := "ok", "ok"
		if sqlDB, err := db.DB(); err != nil || sqlDB.PingContext(ctx) != nil {
			dbState = "error"
		}
		if !ca.Ping(ctx) {
			cacheState = "degraded"
		}
		code := http.StatusOK
		if dbState != "ok" {
			code = http.StatusServiceUnavailable
		}
		c.JSON(code, gin.H{"db": dbState, "cache": cacheState})
	})

	r.GET("/uploads/:name", func(c *gin.Context) {
		name := c.Param("name")
		if strings.ContainsAny(name, "/\\") || strings.HasPrefix(name, ".") {
			c.Status(http.StatusNotFound)
			return
		}
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
		c.File(uploadsDir + "/" + name)
	})

	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	fileServer := http.FileServer(http.FS(sub))
	r.NoRoute(func(c *gin.Context) {
		p := c.Request.URL.Path
		if strings.HasPrefix(p, "/api/") || p == "/ws" {
			c.JSON(http.StatusNotFound, gin.H{"error": gin.H{"code": "NOT_FOUND", "message": "No encontramos lo que buscas."}})
			return
		}
		clean := strings.TrimPrefix(p, "/")
		if clean != "" {
			if f, err := sub.Open(clean); err == nil {
				f.Close()
				if strings.HasPrefix(clean, "assets/") {
					c.Header("Cache-Control", "public, max-age=31536000, immutable")
				}
				fileServer.ServeHTTP(c.Writer, c.Request)
				return
			}
		}
		idx, err := fs.ReadFile(sub, "index.html")
		if err != nil {
			c.String(http.StatusOK, "Mercadito Biker: el frontend aún no está compilado.")
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Data(http.StatusOK, "text/html; charset=utf-8", idx)
	})
}
