package jwt_test

import (
	"testing"
	"time"

	"github.com/scanimal/api/pkg/jwt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testSecret = "test-secret-key"

func TestGenerate_ValidToken(t *testing.T) {
	token, err := jwt.Generate(1, "administrador", "admin@test.com", testSecret, time.Hour)
	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParse_ValidToken(t *testing.T) {
	token, _ := jwt.Generate(42, "animalista", "user@test.com", testSecret, time.Hour)
	claims, err := jwt.Parse(token, testSecret)
	require.NoError(t, err)
	assert.Equal(t, uint64(42), claims.UserID)
	assert.Equal(t, "animalista", claims.Role)
	assert.Equal(t, "user@test.com", claims.Email)
}

func TestParse_WrongSecret(t *testing.T) {
	token, _ := jwt.Generate(1, "usuario", "u@test.com", testSecret, time.Hour)
	_, err := jwt.Parse(token, "wrong-secret")
	assert.Error(t, err)
}

func TestParse_ExpiredToken(t *testing.T) {
	token, _ := jwt.Generate(1, "usuario", "u@test.com", testSecret, -time.Second)
	_, err := jwt.Parse(token, testSecret)
	assert.Error(t, err)
}

func TestParse_MalformedToken(t *testing.T) {
	_, err := jwt.Parse("not.a.valid.token", testSecret)
	assert.Error(t, err)
}
