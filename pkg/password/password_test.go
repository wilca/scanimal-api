package password_test

import (
	"testing"

	"github.com/scanimal/api/pkg/password"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHash_ProducesNonEmptyString(t *testing.T) {
	hash, err := password.Hash("mysecretpassword")
	require.NoError(t, err)
	assert.NotEmpty(t, hash)
	assert.NotEqual(t, "mysecretpassword", hash)
}

func TestHash_DifferentHashesSamePlain(t *testing.T) {
	h1, _ := password.Hash("samepassword")
	h2, _ := password.Hash("samepassword")
	assert.NotEqual(t, h1, h2, "bcrypt hashes should differ due to salt")
}

func TestCompare_Correct(t *testing.T) {
	hash, _ := password.Hash("demo1234")
	assert.True(t, password.Compare(hash, "demo1234"))
}

func TestCompare_Wrong(t *testing.T) {
	hash, _ := password.Hash("demo1234")
	assert.False(t, password.Compare(hash, "wrongpassword"))
}

func TestCompare_EmptyPassword(t *testing.T) {
	hash, _ := password.Hash("demo1234")
	assert.False(t, password.Compare(hash, ""))
}

func TestGenerate_Length(t *testing.T) {
	for _, l := range []int{8, 16, 24} {
		gen := password.Generate(l)
		assert.Len(t, gen, l)
	}
}

func TestGenerate_Uniqueness(t *testing.T) {
	a := password.Generate(16)
	b := password.Generate(16)
	assert.NotEqual(t, a, b)
}
