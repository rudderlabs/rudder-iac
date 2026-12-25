package graph

import (
	"bytes"
	"encoding/json"
	"fmt"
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
	assert.Equal(t, "****2345", masked)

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
	parent := t.TempDir()
	payload, out := runGraph(t, "--location", filepath.Join(parent, "absent"))

	require.NotEmpty(t, payload.Diagnostics, "an empty graph must say why")
	assert.NotContains(t, out, parent)
	assert.Empty(t, payload.Nodes)
}

func writeSpecs(t *testing.T, specs map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range specs {
		require.NoError(t, os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600))
	}
	return dir
}

func TestGraphDescribesADataGraph(t *testing.T) {
	dir := writeSpecs(t, map[string]string{"graph.yaml": `version: rudder/v1
kind: data-graph
metadata:
  name: shop
spec:
  id: shop
  account_id: wh-account-123
  models:
    - id: user
      display_name: User
      type: entity
      table: db.schema.users
      primary_id: id
      root: true
      relationships:
        - id: user-orders
          display_name: Orders
          cardinality: one-to-many
          target: "#data-graph-model:order"
          source_join_key: id
          target_join_key: user_id
    - id: order
      display_name: Order
      type: event
      table: db.schema.orders
      timestamp: created_at
      columns:
        - name: user_id
          display_name: Buyer
`})

	payload, _ := runGraph(t, "--location", dir)

	assert.Empty(t, payload.Diagnostics)
	assert.Equal(t, []projectgraph.Edge{
		{From: "data-graph-model:order", To: "data-graph:shop", Field: "data_graph"},
		{From: "data-graph-model:user", To: "data-graph:shop", Field: "data_graph"},
		{From: "data-graph-relationship:user-orders", To: "data-graph-model:order", Field: "target"},
		{From: "data-graph-relationship:user-orders", To: "data-graph-model:user", Field: "source"},
		{From: "data-graph-relationship:user-orders", To: "data-graph:shop", Field: "data_graph"},
	}, payload.Edges)

	for _, n := range payload.Nodes {
		assert.Equal(t, "graph.yaml", n.File)
		assert.Positive(t, n.Line, "node %s has no line", n.URN)
	}
	assert.Equal(t, []any{map[string]any{"name": "user_id", "display_name": "Buyer", "description": "", "pii_mask": false}},
		nodeByURN(t, payload, "data-graph-model:order").Data["columns"])
}

const importedCategories = `version: %s
kind: categories
metadata:
  name: app
  import:
    workspaces:
      - workspace_id: ws-2
        resources:
          - %s
            remote_id: remote-2
      - workspace_id: ws-1
        resources:
          - %s
            remote_id: remote-1
spec:
  categories:
    - id: actions
      name: Actions
    - id: plain
      name: Plain
`

func TestGraphListsImportIDs(t *testing.T) {
	want := []projectgraph.ImportID{{WorkspaceID: "ws-1", RemoteID: "remote-1"}, {WorkspaceID: "ws-2", RemoteID: "remote-2"}}

	for _, tc := range []struct{ name, version, ref string }{
		{"urn", "rudder/v1", "urn: category:actions"},
		{"deprecated local_id", "rudder/v0.1", "local_id: actions"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := writeSpecs(t, map[string]string{"categories.yaml": fmt.Sprintf(importedCategories, tc.version, tc.ref, tc.ref)})
			payload, _ := runGraph(t, "--location", dir)

			assert.Equal(t, want, nodeByURN(t, payload, "category:actions").Import)
			assert.Empty(t, nodeByURN(t, payload, "category:plain").Import)
		})
	}

	t.Run("manifest", func(t *testing.T) {
		t.Setenv("RUDDERSTACK_X_IMPORT_MERGE", "true")
		payload, _ := runGraph(t, "--location", "../validate/testdata/valid")

		assert.Equal(t, []projectgraph.ImportID{
			{WorkspaceID: "ws-1", RemoteID: "remote-ws-1"},
			{WorkspaceID: "ws-2", RemoteID: "remote-ws-2"},
		}, nodeByURN(t, payload, "property:email_address").Import)
	})
}

func TestGraphAcceptsASingleFile(t *testing.T) {
	payload, _ := runGraph(t, "--location", filepath.Join(fixtures, "project/create/categories.yaml"))

	assert.Empty(t, payload.Diagnostics)
	assert.Equal(t, "categories.yaml", nodeByURN(t, payload, "category:user_actions").File)
}

func TestGraphRejectsAMissingVarFile(t *testing.T) {
	setup(t, "true")
	var stdout bytes.Buffer
	cmd := NewCmdGraph()
	cmd.SetOut(&stdout)
	cmd.SetArgs([]string{"--location", t.TempDir(), "--var-file", filepath.Join(t.TempDir(), "absent.vars.yaml")})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true // as the root command does

	require.ErrorContains(t, cmd.Execute(), "absent.vars.yaml")
	assert.Empty(t, stdout.String(), "a consumer must not read a partial document")
}

func TestGraphMasksNestedDestinationSecrets(t *testing.T) {
	t.Setenv("RUDDER_HOOK_TOKEN", "made-up-token-98765")
	dir := writeSpecs(t, map[string]string{"webhook.yaml": `version: rudder/v1
kind: destination
metadata:
  name: hook
spec:
  id: hook
  display_name: Hook
  type: webhook
  enabled: true
  definition_version: 1
  config:
    webhook_url: https://hooks.example.com/in
    webhook_method: POST
    headers:
      - from: X-Token
        to: "{{ .HOOK_TOKEN }}"
`})

	payload, out := runGraph(t, "--location", dir)

	require.Len(t, payload.Nodes, 1)
	headers := payload.Nodes[0].Data["config"].(map[string]any)["headers"].([]any)
	assert.Equal(t, "****8765", headers[0].(map[string]any)["to"])
	assert.NotContains(t, out, "made-up-token")
}

func TestGraphFollowsASymlinkedLocation(t *testing.T) {
	target := writeSpecs(t, map[string]string{"categories.yaml": `version: rudder/v1
kind: categories
metadata:
  name: app
spec:
  categories:
    - id: actions
      name: Actions
`})
	link := filepath.Join(t.TempDir(), "current")
	require.NoError(t, os.Symlink(target, link))

	payload, _ := runGraph(t, "--location", link)

	assert.Equal(t, "categories.yaml", nodeByURN(t, payload, "category:actions").File)
}

func TestGraphFollowsALinkToASingleFile(t *testing.T) {
	const content = "version: rudder/v1\nkind: categories\nmetadata:\n  name: app\nspec:\n  categories:\n    - id: actions\n      name: Actions\n"

	for _, tc := range []struct{ name, target, link, want string }{
		{"only the target is named like a spec", "categories.yaml", "current", "categories.yaml"},
		{"only the link is named like a spec", "snapshot-123", "current.yaml", "current.yaml"},
		{"the target is named like a variable file", "snapshot.vars.yaml", "current.yaml", "current.yaml"},
		{"both are", "categories.yaml", "current.yml", "categories.yaml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			target := writeSpecs(t, map[string]string{tc.target: content})
			link := filepath.Join(t.TempDir(), tc.link)
			require.NoError(t, os.Symlink(filepath.Join(target, tc.target), link))

			payload, _ := runGraph(t, "--location", link)

			assert.Equal(t, tc.want, nodeByURN(t, payload, "category:actions").File)
		})
	}
}

func TestGraphRejectsABrokenLink(t *testing.T) {
	setup(t, "true")
	link := filepath.Join(t.TempDir(), "current")
	require.NoError(t, os.Symlink("missing", link))

	cmd := NewCmdGraph()
	cmd.SetArgs([]string{"--location", link})
	cmd.SilenceErrors, cmd.SilenceUsage = true, true

	require.ErrorContains(t, cmd.Execute(), "resolving location")
}

func TestGraphReportsABrokenProjectTheSameWayEveryTime(t *testing.T) {
	dir := writeSpecs(t, map[string]string{"x.yaml": "version: rudder/v1\nkind: nonsense\nmetadata:\n  name: x\nspec:\n  a: b\n"})

	payload, first := runGraph(t, "--location", dir)
	require.NotEmpty(t, payload.Diagnostics)
	for range 5 {
		_, again := runGraph(t, "--location", dir)
		require.Equal(t, first, again)
	}
}
