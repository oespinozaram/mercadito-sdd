package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// base deja lo mínimo para que Load no falle por otras razones.
func base(t *testing.T) {
	t.Helper()
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("APP_ENV", "development")
}

func TestRateLimitsDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, RateLimits{UserPerMin: 120, AnonPerMin: 300, LoginPer15Min: 10,
		ForgotPerHour: 20, ResetEmailPerHour: 3, RegisterPerHour: 20}, c.RateLimits)
}

func TestRateLimitsFromEnv(t *testing.T) {
	base(t)
	t.Setenv("RATE_LIMIT_USER_PER_MIN", "20")
	t.Setenv("RATE_LIMIT_ANON_PER_MIN", " 25 ")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, 20, c.RateLimits.UserPerMin)
	assert.Equal(t, 25, c.RateLimits.AnonPerMin)
	assert.Equal(t, 10, c.RateLimits.LoginPer15Min)
}

func TestRateLimitsInvalid(t *testing.T) {
	for _, v := range []string{"0", "-1", "abc"} {
		t.Run(v, func(t *testing.T) {
			base(t)
			t.Setenv("RATE_LIMIT_REGISTER_PER_HOUR", v)
			_, err := Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "RATE_LIMIT_REGISTER_PER_HOUR debe ser un número entero mayor a 0")
		})
	}
}

func TestRateLimitsWithDefaults(t *testing.T) {
	got := RateLimits{UserPerMin: 5}.WithDefaults()
	want := DefaultRateLimits
	want.UserPerMin = 5
	assert.Equal(t, want, got)
	assert.Equal(t, DefaultRateLimits, RateLimits{}.WithDefaults())
}

func TestTrustedProxies(t *testing.T) {
	base(t)
	t.Setenv("TRUSTED_PROXIES", "10.0.0.1, 172.16.0.0/12 ,192.168.0.0/16")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, []string{"10.0.0.1", "172.16.0.0/12", "192.168.0.0/16"}, c.TrustedProxies)

	t.Setenv("TRUSTED_PROXIES", "")
	c, err = Load()
	require.NoError(t, err)
	assert.Nil(t, c.TrustedProxies)
}

func TestGmailProductionRequired(t *testing.T) {
	cases := map[string]struct{ addr, pass, want string }{
		"sin dirección":  {"", "abcdefghijklmnop", "falta la variable GMAIL_ADDRESS"},
		"sin contraseña": {"mb@gmail.com", "", "falta la variable GMAIL_APP_PASSWORD"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			base(t)
			t.Setenv("APP_ENV", "production")
			t.Setenv("SESSION_SECURE", "true")
			t.Setenv("GMAIL_ADDRESS", tc.addr)
			t.Setenv("GMAIL_APP_PASSWORD", tc.pass)
			_, err := Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
		})
	}
}

func TestGmailHalfConfiguredFailsAnywhere(t *testing.T) {
	base(t)
	t.Setenv("GMAIL_ADDRESS", "mb@gmail.com")
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "falta la variable GMAIL_APP_PASSWORD")

	t.Setenv("GMAIL_ADDRESS", "")
	t.Setenv("GMAIL_APP_PASSWORD", "abcdefghijklmnop")
	_, err = Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "falta la variable GMAIL_ADDRESS")
}

func TestGmailEmptyOutsideProductionIsOK(t *testing.T) {
	base(t)
	c, err := Load()
	require.NoError(t, err)
	assert.Empty(t, c.GmailAddress)
	assert.Empty(t, c.GmailAppPassword)
}

func TestGmailInvalidAddress(t *testing.T) {
	base(t)
	t.Setenv("GMAIL_ADDRESS", "no-es-correo")
	t.Setenv("GMAIL_APP_PASSWORD", "abcdefghijklmnop")
	_, err := Load()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "GMAIL_ADDRESS")
}

func TestGmailPasswordSpacesAndFromName(t *testing.T) {
	base(t)
	t.Setenv("GMAIL_ADDRESS", " mb@gmail.com ")
	t.Setenv("GMAIL_APP_PASSWORD", "abcd efgh ijkl mnop")
	t.Setenv("MAIL_FROM_NAME", "   ")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "mb@gmail.com", c.GmailAddress)
	assert.Equal(t, "abcdefghijklmnop", c.GmailAppPassword)
	assert.Equal(t, "Mercadito Biker", c.MailFromName)

	t.Setenv("MAIL_FROM_NAME", "Mercadito Biker Tepic")
	c, err = Load()
	require.NoError(t, err)
	assert.Equal(t, "Mercadito Biker Tepic", c.MailFromName)
}

func TestTrustedProxiesInvalid(t *testing.T) {
	for _, v := range []string{"999.1.1.1", "10.0.0.0/99", "caddy"} {
		t.Run(v, func(t *testing.T) {
			base(t)
			t.Setenv("TRUSTED_PROXIES", v)
			_, err := Load()
			require.Error(t, err)
			assert.Contains(t, err.Error(), "TRUSTED_PROXIES tiene un valor inválido: "+v)
		})
	}
}
