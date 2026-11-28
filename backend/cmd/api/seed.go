package main

import (
	"strconv"
	"strings"

	"errors"
	"fmt"
	"github.com/mercadito-biker/backend/internal/platform/db"

	"github.com/mercadito-biker/backend/internal/config"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// seedAdmin crea o actualiza el primer administrador con ADMIN_EMAIL / ADMIN_PASSWORD.
func seedAdmin(g *gorm.DB, cfg config.Config) error {
	if cfg.AdminEmail == "" || len(cfg.AdminPassword) < 8 {
		return errors.New("define ADMIN_EMAIL y ADMIN_PASSWORD (mínimo 8 caracteres)")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(cfg.AdminPassword), 12)
	if err != nil {
		return err
	}
	err = g.Exec(`INSERT INTO users (email, password_hash, role, status, unlock_status)
		VALUES (?, ?, 'admin', 'active', 'admin')
		ON CONFLICT (email) DO UPDATE SET password_hash = EXCLUDED.password_hash, role = 'admin', status = 'active', updated_at = now()`,
		cfg.AdminEmail, string(hash)).Error
	if err != nil {
		return err
	}
	fmt.Println("Administrador listo:", cfg.AdminEmail)
	return nil
}

// seedDemo carga publicaciones de demostración (api seed-demo --listings=1000). Se niega a correr en producción.
func seedDemo(g *gorm.DB, cfg config.Config, args []string) error {
	if cfg.IsProduction() {
		return errors.New("seed-demo no puede ejecutarse con APP_ENV=production")
	}
	n := 1000
	for _, a := range args {
		if v, ok := strings.CutPrefix(a, "--listings="); ok {
			parsed, err := strconv.Atoi(v)
			if err != nil || parsed < 1 {
				return errors.New("--listings debe ser un número mayor a cero")
			}
			n = parsed
		}
	}
	if err := db.SeedDemo(g, n); err != nil {
		return err
	}
	fmt.Printf("Listo: %d publicaciones de demostración en las zonas «Demo Tepic» y «Demo Xalisco».\n", n)
	return nil
}
