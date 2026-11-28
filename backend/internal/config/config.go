// Package config lee la configuración desde variables de entorno (Principio V: sin secretos en el código).
package config

import (
	"fmt"
	"os"
	"strconv"
)

type Config struct {
	Env           string
	AppURL        string
	HTTPAddr      string
	DatabaseURL   string
	RedisURL      string
	UploadsDir    string
	SessionSecure bool
	SMTPHost      string
	SMTPPort      int
	SMTPUser      string
	SMTPPass      string
	SMTPFrom      string
	AdminEmail    string
	AdminPassword string
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// Load valida lo imprescindible. DATABASE_URL es obligatoria y no tiene valor por defecto.
func Load() (Config, error) {
	port, err := strconv.Atoi(get("SMTP_PORT", "1025"))
	if err != nil {
		return Config{}, fmt.Errorf("SMTP_PORT inválido: %w", err)
	}
	c := Config{
		Env:           get("APP_ENV", "development"),
		AppURL:        get("APP_URL", "http://localhost:8080"),
		HTTPAddr:      get("HTTP_ADDR", ":8080"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		RedisURL:      os.Getenv("REDIS_URL"),
		UploadsDir:    get("UPLOADS_DIR", "./data/uploads"),
		SessionSecure: get("SESSION_SECURE", "false") == "true",
		SMTPHost:      get("SMTP_HOST", ""),
		SMTPPort:      port,
		SMTPUser:      os.Getenv("SMTP_USER"),
		SMTPPass:      os.Getenv("SMTP_PASS"),
		SMTPFrom:      get("SMTP_FROM", "Mercadito Biker <no-responder@localhost>"),
		AdminEmail:    os.Getenv("ADMIN_EMAIL"),
		AdminPassword: os.Getenv("ADMIN_PASSWORD"),
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("falta la variable DATABASE_URL")
	}
	if c.IsProduction() && !c.SessionSecure {
		return Config{}, fmt.Errorf("en producción SESSION_SECURE debe ser true")
	}
	return c, nil
}
