// Package config lee la configuración desde variables de entorno (Principio V: sin secretos en el código).
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/mail"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Env           string
	AppURL        string
	HTTPAddr      string
	DatabaseURL   string
	RedisURL      string
	UploadsDir    string
	SessionSecure bool
	// Correo por Gmail con contraseña de aplicación (data-model.md §1). Servidor, puerto y TLS
	// quedan fijos en el paquete mail (FR-002).
	GmailAddress     string
	GmailAppPassword string // secreto: nunca se registra
	MailFromName     string
	AdminEmail       string
	AdminPassword    string
	RateLimits       RateLimits
	VerifyLimits     VerifyLimits
	TrustedProxies   []string // IP o CIDR cuyo X-Forwarded-For se acepta; vacío = ninguno (FR-018)
}

// RateLimits son las cantidades máximas de cada límite; las ventanas son fijas (data-model.md §2).
type RateLimits struct {
	UserPerMin        int // general con sesión, por cuenta
	AnonPerMin        int // general sin sesión, por IP
	LoginPer15Min     int // inicio de sesión, por IP + correo
	ForgotPerHour     int // restablecer contraseña, por IP
	ResetEmailPerHour int // restablecer contraseña, por correo (silencioso)
	RegisterPerHour   int // registro de cuentas, por IP
}

// DefaultRateLimits son los valores de la spec 002 (FR-010 a FR-013).
var DefaultRateLimits = RateLimits{
	UserPerMin: 120, AnonPerMin: 300, LoginPer15Min: 10,
	ForgotPerHour: 20, ResetEmailPerHour: 3, RegisterPerHour: 20,
}

// VerifyLimits son los límites del correo de verificación (spec 003, FR-010 y FR-022). Van aparte de
// RateLimits; las ventanas también son fijas.
type VerifyLimits struct {
	EmailPerHour int // reenvíos, por cuenta
	IPPerHour    int // reenvíos, por IP
	EmailsPerDay int // correos de toda la app (registros y reenvíos), cada 24 h
}

// DefaultVerifyLimits deja cuota de Gmail libre para recuperar contraseñas: como la ventana es fija,
// en 24 horas pueden salir hasta dos veces EmailsPerDay.
var DefaultVerifyLimits = VerifyLimits{EmailPerHour: 3, IPPerHour: 20, EmailsPerDay: 150}

// WithDefaults completa con el valor por defecto cualquier campo en cero.
func (v VerifyLimits) WithDefaults() VerifyLimits {
	d := DefaultVerifyLimits
	if v.EmailPerHour == 0 {
		v.EmailPerHour = d.EmailPerHour
	}
	if v.IPPerHour == 0 {
		v.IPPerHour = d.IPPerHour
	}
	if v.EmailsPerDay == 0 {
		v.EmailsPerDay = d.EmailsPerDay
	}
	return v
}

// WithDefaults completa con el valor por defecto cualquier campo en cero, para que una Config
// construida a mano (pruebas) nunca deje la app sin límites por accidente.
func (r RateLimits) WithDefaults() RateLimits {
	d := DefaultRateLimits
	pick := func(v, def int) int {
		if v == 0 {
			return def
		}
		return v
	}
	return RateLimits{
		UserPerMin:        pick(r.UserPerMin, d.UserPerMin),
		AnonPerMin:        pick(r.AnonPerMin, d.AnonPerMin),
		LoginPer15Min:     pick(r.LoginPer15Min, d.LoginPer15Min),
		ForgotPerHour:     pick(r.ForgotPerHour, d.ForgotPerHour),
		ResetEmailPerHour: pick(r.ResetEmailPerHour, d.ResetEmailPerHour),
		RegisterPerHour:   pick(r.RegisterPerHour, d.RegisterPerHour),
	}
}

func (c Config) IsProduction() bool { return c.Env == "production" }

func get(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

// positive lee un entero mayor a 0, o devuelve el valor por defecto si la variable no existe.
func positive(key string, def int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return def, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("%s debe ser un número entero mayor a 0", key)
	}
	return n, nil
}

func loadRateLimits() (RateLimits, error) {
	d := DefaultRateLimits
	var r RateLimits
	var err error
	fields := []struct {
		key string
		def int
		dst *int
	}{
		{"RATE_LIMIT_USER_PER_MIN", d.UserPerMin, &r.UserPerMin},
		{"RATE_LIMIT_ANON_PER_MIN", d.AnonPerMin, &r.AnonPerMin},
		{"RATE_LIMIT_LOGIN_PER_15MIN", d.LoginPer15Min, &r.LoginPer15Min},
		{"RATE_LIMIT_FORGOT_PER_HOUR", d.ForgotPerHour, &r.ForgotPerHour},
		{"RATE_LIMIT_RESET_EMAIL_PER_HOUR", d.ResetEmailPerHour, &r.ResetEmailPerHour},
		{"RATE_LIMIT_REGISTER_PER_HOUR", d.RegisterPerHour, &r.RegisterPerHour},
	}
	for _, f := range fields {
		if *f.dst, err = positive(f.key, f.def); err != nil {
			return RateLimits{}, err
		}
	}
	return r, nil
}

func loadVerifyLimits() (v VerifyLimits, err error) {
	d := DefaultVerifyLimits
	if v.EmailPerHour, err = positive("RATE_LIMIT_VERIFY_EMAIL_PER_HOUR", d.EmailPerHour); err != nil {
		return VerifyLimits{}, err
	}
	if v.IPPerHour, err = positive("RATE_LIMIT_VERIFY_IP_PER_HOUR", d.IPPerHour); err != nil {
		return VerifyLimits{}, err
	}
	if v.EmailsPerDay, err = positive("RATE_LIMIT_VERIFY_EMAILS_PER_DAY", d.EmailsPerDay); err != nil {
		return VerifyLimits{}, err
	}
	return v, nil
}

// parseTrustedProxies acepta una lista de IP o CIDR separados por comas.
func parseTrustedProxies(raw string) ([]string, error) {
	var out []string
	for _, p := range strings.Split(raw, ",") {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if net.ParseIP(p) == nil {
			if _, _, err := net.ParseCIDR(p); err != nil {
				return nil, fmt.Errorf("TRUSTED_PROXIES tiene un valor inválido: %s", p)
			}
		}
		out = append(out, p)
	}
	return out, nil
}

const defaultFromName = "Mercadito Biker"

// oldMailVars son las variables del correo genérico de la spec 001, que ya no se usan.
var oldMailVars = []string{"SMTP_HOST", "SMTP_PORT", "SMTP_USER", "SMTP_PASS", "SMTP_FROM"}

// loadMail lee y valida la configuración de Gmail (FR-006, FR-022; data-model.md §1).
func loadMail(production bool) (addr, pass, fromName string, err error) {
	addr = strings.TrimSpace(os.Getenv("GMAIL_ADDRESS"))
	pass = strings.Join(strings.Fields(os.Getenv("GMAIL_APP_PASSWORD")), "") // Google la muestra con espacios
	fromName = strings.TrimSpace(os.Getenv("MAIL_FROM_NAME"))
	if fromName == "" {
		fromName = defaultFromName
	}

	missAddr := fmt.Errorf("falta la variable GMAIL_ADDRESS (correo de Gmail desde el que se envían los correos)")
	missPass := fmt.Errorf("falta la variable GMAIL_APP_PASSWORD (contraseña de aplicación de Gmail; ver deploy/README.md)")
	switch {
	case addr == "" && pass == "":
		if production {
			return "", "", "", missAddr
		}
		return "", "", fromName, nil // desarrollo: el correo solo se registra (FR-007)
	case addr == "":
		return "", "", "", missAddr
	case pass == "":
		return "", "", "", missPass
	}
	if a, perr := mail.ParseAddress(addr); perr != nil || a.Address != addr {
		return "", "", "", fmt.Errorf("GMAIL_ADDRESS no es un correo válido: %s", addr)
	}
	if len(pass) != 16 {
		slog.Warn("GMAIL_APP_PASSWORD no tiene los 16 caracteres que entrega Gmail; revisa que la copiaste completa")
	}
	return addr, pass, fromName, nil
}

// warnOldMailVars avisa si quedan variables del correo genérico anterior (FR-022).
func warnOldMailVars() {
	for _, k := range oldMailVars {
		if os.Getenv(k) != "" {
			slog.Warn("Las variables SMTP_* ya no se usan; configura GMAIL_ADDRESS y GMAIL_APP_PASSWORD", "variable", k)
			return
		}
	}
}

// Load valida lo imprescindible. DATABASE_URL es obligatoria y no tiene valor por defecto.
func Load() (Config, error) {
	env := get("APP_ENV", "development")
	warnOldMailVars()
	gmailAddr, gmailPass, fromName, err := loadMail(env == "production")
	if err != nil {
		return Config{}, err
	}
	limits, err := loadRateLimits()
	if err != nil {
		return Config{}, err
	}
	verify, err := loadVerifyLimits()
	if err != nil {
		return Config{}, err
	}
	proxies, err := parseTrustedProxies(os.Getenv("TRUSTED_PROXIES"))
	if err != nil {
		return Config{}, err
	}
	c := Config{
		Env:              env,
		AppURL:           get("APP_URL", "http://localhost:8080"),
		HTTPAddr:         get("HTTP_ADDR", ":8080"),
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		RedisURL:         os.Getenv("REDIS_URL"),
		UploadsDir:       get("UPLOADS_DIR", "./data/uploads"),
		SessionSecure:    get("SESSION_SECURE", "false") == "true",
		GmailAddress:     gmailAddr,
		GmailAppPassword: gmailPass,
		MailFromName:     fromName,
		AdminEmail:       os.Getenv("ADMIN_EMAIL"),
		AdminPassword:    os.Getenv("ADMIN_PASSWORD"),
		RateLimits:       limits,
		VerifyLimits:     verify,
		TrustedProxies:   proxies,
	}
	if c.DatabaseURL == "" {
		return Config{}, fmt.Errorf("falta la variable DATABASE_URL")
	}
	if c.IsProduction() && !c.SessionSecure {
		return Config{}, fmt.Errorf("en producción SESSION_SECURE debe ser true")
	}
	return c, nil
}
