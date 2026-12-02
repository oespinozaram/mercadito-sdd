// Package auth: registro, inicio de sesión y restablecimiento de contraseña (FR-001 a FR-005).
package auth

import (
	"context"
	"errors"
	"io"
	"net/mail"
	"strings"

	"github.com/google/uuid"
	"github.com/mercadito-biker/backend/internal/platform/cache"
	"github.com/mercadito-biker/backend/internal/platform/clock"
	"github.com/mercadito-biker/backend/internal/platform/httpx"
	pmail "github.com/mercadito-biker/backend/internal/platform/mail"
	"github.com/mercadito-biker/backend/internal/platform/storage"
	"github.com/mercadito-biker/backend/internal/users"
	"github.com/mercadito-biker/backend/internal/zones"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// BcryptCost se baja en las pruebas para que no tarden.
var BcryptCost = 12

// dummyHash iguala el tiempo de respuesta cuando el correo no existe.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("no-existe"), 10)

type Service struct {
	DB       *gorm.DB
	Cache    *cache.Cache
	Clock    clock.Clock
	Mailer   pmail.Sender
	Store    *storage.Store
	Zones    *zones.Service
	AppURL   string
	Sessions *httpx.Sessions
	// ResetEmailPerHour limita en silencio las solicitudes de restablecimiento por correo (FR-011).
	ResetEmailPerHour int
	// VerifyEmailsPerDay es el tope diario de correos de verificación de toda la app (spec 003, FR-022).
	VerifyEmailsPerDay int
}

// normalizeEmail es la definición única de "correo normalizado" (data-model.md §2): la usan las
// claves de los límites de login y de restablecimiento, para que no se puedan esquivar con
// mayúsculas o espacios.
func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

type RiderInput struct {
	Email           string `json:"email"`
	Password        string `json:"password"`
	PasswordConfirm string `json:"passwordConfirm"`
	DisplayName     string `json:"displayName"`
	Label           string `json:"label"`
	Phone           string `json:"phone"`
	ZoneID          int    `json:"zoneId"`
}

type ShopInput struct {
	Email           string
	Password        string
	PasswordConfirm string
	BusinessName    string
	Address         string
	Phone           string
	ZoneID          int
	Logo            io.Reader // opcional
}

func normEmail(e string) (string, error) {
	e = normalizeEmail(e)
	a, err := mail.ParseAddress(e)
	if err != nil || a.Address != e || !strings.Contains(e[strings.Index(e, "@"):], ".") {
		return "", httpx.InvalidField("email", "Escribe un correo válido.")
	}
	return e, nil
}

func checkPassword(p string) error {
	if len(p) < 8 {
		return httpx.InvalidField("password", "La contraseña debe tener al menos 8 caracteres.")
	}
	if len(p) > 72 {
		return httpx.InvalidField("password", "La contraseña es demasiado larga (máximo 72 caracteres).")
	}
	return nil
}

// checkPasswordConfirm solo compara, tal como se escribieron; la confirmación no se guarda (spec 003,
// FR-002 y FR-003).
func checkPasswordConfirm(p, confirm string) error {
	if p != confirm {
		return httpx.InvalidField("passwordConfirm", "Las contraseñas no coinciden.")
	}
	return nil
}

func (s *Service) checkZone(ctx context.Context, zoneID int) error {
	if zoneID == 0 || !s.Zones.IsActive(ctx, zoneID) {
		return httpx.Err("ZONE_UNAVAILABLE")
	}
	return nil
}

// RegisterRider crea una cuenta de ciclista/mecánico: activa y bloqueada para publicar (FR-001, FR-003).
func (s *Service) RegisterRider(ctx context.Context, in RiderInput) (uuid.UUID, error) {
	email, err := normEmail(in.Email)
	if err != nil {
		return uuid.Nil, err
	}
	if err := checkPassword(in.Password); err != nil {
		return uuid.Nil, err
	}
	if err := checkPasswordConfirm(in.Password, in.PasswordConfirm); err != nil {
		return uuid.Nil, err
	}
	name, err := users.CheckLen("displayName", in.DisplayName, 2, 80, "El nombre")
	if err != nil {
		return uuid.Nil, err
	}
	if in.Label != "ciclista" && in.Label != "mecanico" {
		return uuid.Nil, httpx.InvalidField("label", "Elige Ciclista o Mecánico.")
	}
	phone, ok := users.NormalizePhone(in.Phone)
	if !ok {
		return uuid.Nil, httpx.InvalidField("phone", "Escribe un teléfono de 10 dígitos.")
	}
	if err := s.checkZone(ctx, in.ZoneID); err != nil {
		return uuid.Nil, err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), BcryptCost)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	var token string
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u := users.User{Email: email, PasswordHash: string(hash), Role: "rider", Status: "active", ZoneID: &in.ZoneID, UnlockStatus: "locked"}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		id = u.ID
		if err := tx.Create(&users.RiderProfile{UserID: u.ID, DisplayName: name, Label: in.Label, Phone: phone}).Error; err != nil {
			return err
		}
		token, err = s.issueVerification(tx, u.ID)
		return err
	})
	if err != nil {
		return uuid.Nil, mapDup(err)
	}
	s.sendFirstVerification(ctx, email, token)
	return id, nil
}

// RegisterShop crea una cuenta de tienda en revisión hasta que el administrador la apruebe (FR-002).
func (s *Service) RegisterShop(ctx context.Context, in ShopInput) (uuid.UUID, error) {
	email, err := normEmail(in.Email)
	if err != nil {
		return uuid.Nil, err
	}
	if err := checkPassword(in.Password); err != nil {
		return uuid.Nil, err
	}
	if err := checkPasswordConfirm(in.Password, in.PasswordConfirm); err != nil {
		return uuid.Nil, err
	}
	biz, err := users.CheckLen("businessName", in.BusinessName, 2, 120, "La razón social")
	if err != nil {
		return uuid.Nil, err
	}
	addr, err := users.CheckLen("address", in.Address, 5, 200, "La dirección")
	if err != nil {
		return uuid.Nil, err
	}
	phone, ok := users.NormalizePhone(in.Phone)
	if !ok {
		return uuid.Nil, httpx.InvalidField("phone", "Escribe un teléfono de 10 dígitos.")
	}
	if err := s.checkZone(ctx, in.ZoneID); err != nil {
		return uuid.Nil, err
	}
	var logo *string
	if in.Logo != nil {
		name, _, err := s.Store.Save(in.Logo)
		if err != nil {
			return uuid.Nil, users.ImageError("logo", err)
		}
		logo = &name
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), BcryptCost)
	if err != nil {
		return uuid.Nil, err
	}
	var id uuid.UUID
	var token string
	err = s.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		u := users.User{Email: email, PasswordHash: string(hash), Role: "shop", Status: "pending_review", ZoneID: &in.ZoneID, UnlockStatus: "locked"}
		if err := tx.Create(&u).Error; err != nil {
			return err
		}
		id = u.ID
		if err := tx.Create(&users.ShopProfile{UserID: u.ID, BusinessName: biz, Address: addr, Phone: phone, LogoPath: logo}).Error; err != nil {
			return err
		}
		token, err = s.issueVerification(tx, u.ID)
		return err
	})
	if err != nil {
		if logo != nil {
			s.Store.Delete(*logo)
		}
		return uuid.Nil, mapDup(err)
	}
	s.sendFirstVerification(ctx, email, token)
	return id, nil
}

func mapDup(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return httpx.Err("EMAIL_TAKEN")
	}
	return err
}

// Login valida las credenciales. Las cuentas suspendidas no pueden entrar (FR-049).
func (s *Service) Login(ctx context.Context, email, password string) (uuid.UUID, error) {
	email = normalizeEmail(email)
	var u struct {
		ID           uuid.UUID
		PasswordHash string
		Status       string
	}
	res := s.DB.WithContext(ctx).Raw(`SELECT id, password_hash, status::text AS status FROM users WHERE email = ?`, email).Scan(&u)
	if res.Error != nil {
		return uuid.Nil, res.Error
	}
	if res.RowsAffected == 0 {
		bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return uuid.Nil, httpx.Err("INVALID_CREDENTIALS")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return uuid.Nil, httpx.Err("INVALID_CREDENTIALS")
	}
	if u.Status == "suspended" {
		return uuid.Nil, httpx.Err("ACCOUNT_SUSPENDED")
	}
	return u.ID, nil
}
