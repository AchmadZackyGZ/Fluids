package security_test

import (
	"testing"
	"time"

	"github.com/AchmadZackyGZ/fluids/server/internal/platform/security"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateAndValidateToken_Sukses(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret-uji-jwt")

	token, err := security.GenerateToken("user-1", "a@b.com", "zacky")
	require.NoError(t, err)

	claims, err := security.ValidateToken(token)
	require.NoError(t, err)
	assert.Equal(t, "user-1", claims.UserID)
	assert.Equal(t, "a@b.com", claims.Email)
	assert.Equal(t, "zacky", claims.Username)
}

// Regresi: sebelumnya jwt.go hardcode 24 jam, tidak sesuai ADR-007 (15 menit).
func TestGenerateToken_ExpirySesuai15Menit(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret-uji-jwt")

	token, err := security.GenerateToken("user-1", "a@b.com", "zacky")
	require.NoError(t, err)

	claims, err := security.ValidateToken(token)
	require.NoError(t, err)

	durasi := claims.ExpiresAt.Time.Sub(claims.IssuedAt.Time)
	assert.Equal(t, 15*time.Minute, durasi, "access token wajib berlaku 15 menit")
}

func TestValidateToken_SecretSalahDitolak(t *testing.T) {
	t.Setenv("JWT_SECRET", "secret-A")
	token, err := security.GenerateToken("user-1", "a@b.com", "zacky")
	require.NoError(t, err)

	t.Setenv("JWT_SECRET", "secret-B")
	_, err = security.ValidateToken(token)
	assert.Error(t, err)
}
