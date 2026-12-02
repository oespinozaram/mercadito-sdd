package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifyLimitsDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, VerifyLimits{EmailPerHour: 3, IPPerHour: 20, EmailsPerDay: 150}, c.VerifyLimits)
}

func TestVerifyLimitsFromEnv(t *testing.T) {
	base(t)
	t.Setenv("RATE_LIMIT_VERIFY_EMAIL_PER_HOUR", "5")
	t.Setenv("RATE_LIMIT_VERIFY_IP_PER_HOUR", "7")
	t.Setenv("RATE_LIMIT_VERIFY_EMAILS_PER_DAY", "9")
	c, err := Load()
	require.NoError(t, err)
	assert.Equal(t, VerifyLimits{EmailPerHour: 5, IPPerHour: 7, EmailsPerDay: 9}, c.VerifyLimits)
}

func TestVerifyLimitsInvalid(t *testing.T) {
	for _, key := range []string{"RATE_LIMIT_VERIFY_EMAIL_PER_HOUR", "RATE_LIMIT_VERIFY_IP_PER_HOUR", "RATE_LIMIT_VERIFY_EMAILS_PER_DAY"} {
		for _, v := range []string{"0", "-1", "muchos", "1.5"} {
			t.Run(key+"="+v, func(t *testing.T) {
				base(t)
				t.Setenv(key, v)
				_, err := Load()
				require.Error(t, err)
				assert.Equal(t, key+" debe ser un número entero mayor a 0", err.Error())
			})
		}
	}
}

func TestVerifyLimitsWithDefaults(t *testing.T) {
	assert.Equal(t, DefaultVerifyLimits, VerifyLimits{}.WithDefaults())
	assert.Equal(t, VerifyLimits{EmailPerHour: 1, IPPerHour: 20, EmailsPerDay: 2}, VerifyLimits{EmailPerHour: 1, EmailsPerDay: 2}.WithDefaults())
}
