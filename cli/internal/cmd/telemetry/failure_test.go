package telemetry

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
)

// brokenProjectError loads a real project whose only spec is not valid YAML, in
// a file whose name and content must never reach an event.
func brokenProjectError(t *testing.T) error {
	t.Helper()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "customer_email.yaml"), []byte("kind: [customer_email\n"), 0o600))

	err := project.New(testutils.NewMockProvider(nil, nil)).Load(dir)
	require.ErrorIs(t, err, project.ErrValidationFailed)
	return err
}

func setTerminal(t *testing.T, attached bool) {
	t.Helper()
	original := atTerminal
	atTerminal = func() bool { return attached }
	t.Cleanup(func() { atTerminal = original })
}

func clearAgentEnv(t *testing.T) {
	t.Helper()
	for _, env := range []string{
		"RUDDERSTACK_CLI_AGENT", "RUDDERSTACK_CLI_SKILL", "AI_AGENT", "CLAUDECODE", "CURSOR_AGENT",
		"CODEX_SANDBOX", "CODEX_THREAD_ID", "GEMINI_CLI", "OPENCODE", "AUGMENT_AGENT", "ANTIGRAVITY_AGENT",
	} {
		t.Setenv(env, "")
	}
}

func TestEventPropsFailure(t *testing.T) {
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	useTempState(t)

	t.Run("a success carries neither field", func(t *testing.T) {
		props := eventProps("validate", nil)
		assert.NotContains(t, props, "failure_class")
		assert.NotContains(t, props, "rule_ids")
	})

	t.Run("a validation failure names its rules and nothing the user wrote", func(t *testing.T) {
		props := eventProps("validate", fmt.Errorf("validating project: %w", brokenProjectError(t)))
		assert.Equal(t, "validation", props["failure_class"])
		assert.Equal(t, []string{"project/spec-syntax-parse-valid"}, props["rule_ids"])
		assert.NotContains(t, fmt.Sprint(props), "customer_email")
	})

	t.Run("any other failure carries a class alone", func(t *testing.T) {
		props := eventProps("apply", &client.APIError{HTTPStatusCode: 409, Message: "customer_email exists"})
		assert.Equal(t, "conflict", props["failure_class"])
		assert.NotContains(t, props, "rule_ids")
		assert.NotContains(t, fmt.Sprint(props), "customer_email")

		assert.Equal(t, "other", eventProps("apply", errors.New("boom"))["failure_class"])
	})
}

func TestEventPropsInterface(t *testing.T) {
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	useTempState(t)

	for _, tc := range []struct {
		name     string
		env      map[string]string
		terminal bool
		want     string
	}{
		{"a person at a terminal", nil, true, "human"},
		{"an agent, even with a terminal", map[string]string{"CLAUDECODE": "1"}, true, "agent"},
		{"a CI job", map[string]string{"GITHUB_ACTIONS": "true"}, false, "ci"},
		{"the official workflow with no platform named", map[string]string{"RUDDERSTACK_CLI_WORKFLOW_VERSION": "v1"}, false, "ci"},
		{"an agent in a CI job", map[string]string{"GITHUB_ACTIONS": "true", "CLAUDECODE": "1"}, false, "agent"},
		{"nothing to tell by", nil, false, "unknown"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clearCIEnv(t)
			clearAgentEnv(t)
			setTerminal(t, tc.terminal)
			for key, value := range tc.env {
				t.Setenv(key, value)
			}
			assert.Equal(t, tc.want, eventProps("apply", nil)["interface"])
		})
	}
}
