package graph

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/projectgraph"
)

const fixtures = "../../../../tests/testdata"

// setup points the CLI at an empty home with no token, which is what proves the
// command needs neither a login nor the API.
func setup(t *testing.T, enabled string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(config.AccessTokenEnvVar, "")
	t.Setenv("RUDDERSTACK_API_URL", "http://127.0.0.1:1")
	t.Setenv(config.ExperimentalEnvVar, "true")
	t.Setenv("RUDDERSTACK_X_GRAPH", enabled)
	config.InitConfig(filepath.Join(home, "config.json"))
}

func runGraph(t *testing.T, args ...string) (projectgraph.Payload, string) {
	t.Helper()
	setup(t, "true")

	var stdout bytes.Buffer
	cmd := NewCmdGraph()
	cmd.SetOut(&stdout)
	cmd.SetArgs(args)
	require.NoError(t, cmd.Execute())

	var payload projectgraph.Payload
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &payload), "stdout must be JSON, got:\n%s", stdout.String())
	return payload, stdout.String()
}

func projectArgs(location string) []string {
	return []string{"--location", location, "--var-file", filepath.Join(fixtures, "project/substitution.vars.yaml")}
}

func nodeByURN(t *testing.T, payload projectgraph.Payload, urn string) projectgraph.Node {
	t.Helper()
	for _, n := range payload.Nodes {
		if n.URN == urn {
			return n
		}
	}
	require.Failf(t, "node not found", "%s", urn)
	return projectgraph.Node{}
}

func TestGraphNeedsTheExperimentalFlag(t *testing.T) {
	setup(t, "false")
	cmd := NewCmdGraph()
	cmd.SetArgs(nil)
	cmd.SilenceErrors, cmd.SilenceUsage = true, true
	assert.ErrorIs(t, cmd.Execute(), errDisabled)
}

func TestGraphDescribesAValidProject(t *testing.T) {
	location := filepath.Join(fixtures, "project/create")
	payload, _ := runGraph(t, projectArgs(location)...)

	assert.Empty(t, payload.Diagnostics)
	assert.Empty(t, payload.Cycle)
	require.NotEmpty(t, payload.Nodes)

	urns := map[string]bool{}
	for _, n := range payload.Nodes {
		urns[n.URN] = true
		assert.Positive(t, n.Line, "node %s has no line", n.URN)
		assert.FileExists(t, filepath.Join(location, n.File), "node %s", n.URN)
	}
	for _, e := range payload.Edges {
		assert.True(t, urns[e.From], "edge source %s is not a node", e.From)
		assert.True(t, urns[e.To], "edge target %s is not a node", e.To)
		assert.NotEmpty(t, e.Field, "edge %s to %s has no field", e.From, e.To)
	}

	// An import statement is the only thing linking these two.
	assert.Contains(t, payload.Edges, projectgraph.Edge{
		From: "transformation:greeting_transform", To: "transformation-library:utils_library", Field: "code",
	})
	assert.Equal(t, "transformations/python/python_utils_library.py",
		nodeByURN(t, payload, "transformation-library:python_utils_library").Data["file"])
	assert.Equal(t, "category:user_actions", nodeByURN(t, payload, "event:api_tracking").Data["categoryId"])
}

func TestGraphIsIdenticalAcrossCheckouts(t *testing.T) {
	first, second := t.TempDir(), t.TempDir()
	source := os.DirFS(filepath.Join(fixtures, "project/create"))
	require.NoError(t, os.CopyFS(first, source))
	require.NoError(t, os.CopyFS(second, source))

	_, a := runGraph(t, projectArgs(first)...)
	_, b := runGraph(t, projectArgs(second)...)

	assert.Equal(t, a, b)
	assert.NotContains(t, a, first)
}

func TestGraphMasksSecrets(t *testing.T) {
	payload, out := runGraph(t,
		"--location", filepath.Join(fixtures, "retl_connections/create"),
		"--var-file", filepath.Join(fixtures, "retl_connections/credentials.vars.yaml"),
	)

	account := nodeByURN(t, payload, "account:retl-pg")
	masked := account.Data["config"].(map[string]any)["password"]
	assert.Regexp(t, `^\*{3,4}`, masked)

	vars, err := os.ReadFile(filepath.Join(fixtures, "retl_connections/credentials.vars.yaml"))
	require.NoError(t, err)
	for _, line := range bytes.Split(vars, []byte("\n")) {
		if _, value, ok := bytes.Cut(line, []byte(": ")); ok && !bytes.HasPrefix(line, []byte("#")) {
			assert.NotContains(t, out, string(bytes.Trim(value, `"' `)))
		}
	}
}

// A project mid-edit still has to produce a graph, because that is when a
// reader needs to see what the broken reference points away from.
func TestGraphReportsABrokenReference(t *testing.T) {
	broken := t.TempDir()
	require.NoError(t, os.CopyFS(broken, os.DirFS(filepath.Join(fixtures, "project/create"))))

	path := filepath.Join(broken, "events.yaml")
	content, err := os.ReadFile(path)
	require.NoError(t, err)
	content = bytes.ReplaceAll(content,
		[]byte("#/categories/app_categories/user_actions"),
		[]byte("#/categories/app_categories/ghost_category"))
	require.NoError(t, os.WriteFile(path, content, 0o600))

	payload, _ := runGraph(t, projectArgs(broken)...)

	require.Len(t, payload.Diagnostics, 1)
	assert.Contains(t, payload.Diagnostics[0].Message, "ghost_category")
	assert.Equal(t, "events.yaml", payload.Diagnostics[0].File)
	assert.Positive(t, payload.Diagnostics[0].Line)
	assert.NotEmpty(t, payload.Nodes)
}

func TestGraphReportsAMissingProject(t *testing.T) {
	payload, _ := runGraph(t, "--location", filepath.Join(t.TempDir(), "absent"))

	require.NotEmpty(t, payload.Diagnostics, "an empty graph must say why")
	assert.Empty(t, payload.Nodes)
}
