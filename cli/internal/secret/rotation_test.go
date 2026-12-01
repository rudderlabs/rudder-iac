package secret

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestRotationDefaultsOn(t *testing.T) {
	assert.False(t, RotationDisabled(context.Background()))
	assert.True(t, RotationDisabled(WithoutRotation(context.Background())))
}

func TestStripSecrets(t *testing.T) {
	in := map[string]any{"a": "x", "pw": "s", "nested": map[string]any{"token": "t", "keep": 1}}
	out := StripSecrets(in, []string{"pw", "nested.token"})
	assert.Equal(t, map[string]any{"a": "x", "nested": map[string]any{"keep": 1}}, out)
	assert.Contains(t, in, "pw", "input is not mutated")
}
