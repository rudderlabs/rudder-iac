package auth

import (
	"bytes"
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Login must use the browser flow with no experimental flag set: the
// confirmation code and sign-in URL only print on that path.
func TestLoginUsesBrowserFlowByDefault(t *testing.T) {
	t.Setenv("RUDDERSTACK_CLI_EXPERIMENTAL", "")
	t.Setenv("RUDDERSTACK_X_BROWSER_LOGIN", "")

	var stderr bytes.Buffer
	cmd := NewCmdAuth()
	cmd.SetErr(&stderr)
	cmd.SetOut(&bytes.Buffer{})
	cmd.SetArgs([]string{"login", "--no-browser"})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	err := cmd.ExecuteContext(ctx)
	require.Error(t, err, "no one approves the sign-in, so the wait ends with the context")
	assert.Contains(t, stderr.String(), "Confirmation code:")
	assert.Contains(t, stderr.String(), "/cli-login?")
}
