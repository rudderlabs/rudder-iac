package telemetry

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

func TestNeverSendIsNotCollected(t *testing.T) {
	for _, key := range neverSend {
		assert.False(t, collected[key], "%q is on the never-send list and in collected", key)
	}
}

// TestEventPropsSendNothingForbidden passes every never-send key, and a key no
// one has listed, through eventProps. None may reach the event, and neither may
// the text of the command's error.
func TestEventPropsSendNothingForbidden(t *testing.T) {
	clearCIEnv(t)
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	useTempState(t)

	const secret = "properties.yaml: unique-name failed for property customer_email in /home/acme/specs"

	extras := []KV{{K: "not_listed_anywhere", V: secret}}
	for _, key := range neverSend {
		extras = append(extras, KV{K: key, V: secret})
	}

	props := eventProps("apply", errors.New(secret), extras...)

	for _, key := range append(neverSend, "not_listed_anywhere") {
		assert.NotContains(t, props, key)
	}
	assert.NotContains(t, fmt.Sprint(props), "customer_email", "the error's text reached the event")
}

// TestEventPropsSendEverythingCollected sets every input eventProps reads, so a
// property it adds itself and forgets to list in collected fails here instead
// of being dropped without a word.
func TestEventPropsSendEverythingCollected(t *testing.T) {
	clearCIEnv(t)
	t.Setenv("RUDDERSTACK_CLI_CI_PLATFORM", "github-actions")
	t.Setenv("RUDDERSTACK_CLI_WORKFLOW_VERSION", "v1")
	t.Setenv("RUDDERSTACK_CLI_AGENT", "test-agent")
	t.Setenv("RUDDERSTACK_CLI_SKILL", "rudder-setup")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	useTempState(t)
	SetWorkspace(&client.Workspace{ID: "ws-1"})
	t.Cleanup(func() { workspaceID.Store("") })

	props := eventProps("apply", brokenProjectError(t), KV{K: "stage", V: "pre_run"})

	for _, key := range []string{
		"command", "errored", "stage", "session_id", "project_id", "experimental",
		"ci_platform", "cli_workflow_version", "agent", "skill", "workspace_id",
		"interface", "failure_class", "rule_ids",
	} {
		assert.Contains(t, props, key)
	}
}

// TestEveryReportedKeyIsCollected reads every KV{K: "..."} the commands pass.
// eventProps drops a key that is not in collected, so without this test a new
// property would vanish without anyone noticing, and a forbidden one would
// pass review because nothing visibly changed.
func TestEveryReportedKeyIsCollected(t *testing.T) {
	root := filepath.Join("..")
	fset := token.NewFileSet()
	found := 0

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}

		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}

		ast.Inspect(file, func(n ast.Node) bool {
			kv, ok := n.(*ast.KeyValueExpr)
			if !ok {
				return true
			}
			if ident, ok := kv.Key.(*ast.Ident); !ok || ident.Name != "K" {
				return true
			}
			lit, ok := kv.Value.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			key, err := strconv.Unquote(lit.Value)
			require.NoError(t, err)

			found++
			assert.True(t, collected[key], "%s passes %q, which is not in collected (fields.go)", fset.Position(lit.Pos()), key)
			return true
		})
		return nil
	})
	require.NoError(t, err)
	require.NotZero(t, found, "found no KV keys; the walk is looking in the wrong place")
}
