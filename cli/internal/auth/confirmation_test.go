package auth

import (
	"regexp"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewConfirmationCode(t *testing.T) {
	t.Parallel()

	code, err := newConfirmationCode()

	require.NoError(t, err)
	assert.Regexp(t, regexp.MustCompile(`^[2-9A-HJKMNP-Z]{4}-[2-9A-HJKMNP-Z]{4}$`), code)
}

// The sign-in page hashes the same way, and its test uses the same vector.
func TestConfirmationHash(t *testing.T) {
	t.Parallel()

	const want = "b1badf7ddda3f6d2b40563e1f16b4d74b7f3cabe7ba746433019850d053700cb"

	assert.Equal(t, want, confirmationHash("K7QM-3XPD"))
	assert.Equal(t, want, confirmationHash("k7qm 3xpd"))
}
