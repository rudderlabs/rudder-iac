package project

import (
	"errors"
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// enableImportMerge flips the experimental flag on for tests that exercise the
// real New/Load path (which reads global config), restoring it afterwards.
func enableImportMerge(t *testing.T) {
	t.Helper()
	prevExp, prevFlag := viper.Get("experimental"), viper.Get("flags.importMerge")
	viper.Set("experimental", true)
	viper.Set("flags.importMerge", true)
	t.Cleanup(func() {
		viper.Set("experimental", prevExp)
		viper.Set("flags.importMerge", prevFlag)
	})
}

// manifestWiringLoader returns a fixed set of raw specs for Load.
type manifestWiringLoader struct {
	specs map[string]*specs.RawSpec
}

func (l *manifestWiringLoader) Load(string) (map[string]*specs.RawSpec, error) {
	return l.specs, nil
}

const importManifestYAML = `version: rudder/v1
kind: import-manifest
metadata:
  name: import-manifest
spec:
  workspaces:
    - workspace_id: ws-1
      resources:
        - urn: "event-stream-source:my-src"
          remote_id: rid-1
`

// TestProject_Load_RoutesImportManifestToProvider proves loadSpec classifies an
// import-manifest spec as project-level and routes it to the import-manifest
// provider (not the resource provider), and that the provider accumulates it.
func TestProject_Load_RoutesImportManifestToProvider(t *testing.T) {
	enableImportMerge(t)

	loader := &manifestWiringLoader{specs: map[string]*specs.RawSpec{
		"import-manifest.yaml": {Data: []byte(importManifestYAML)},
	}}

	p := New(testutils.NewMockProvider(nil, nil), WithLoader(loader)).(*project)

	require.NoError(t, p.Load("dummy"))

	// The resource provider must NOT have received the manifest spec — it was
	// routed to the import-manifest provider instead.
	mp := p.provider.(*testutils.MockProvider)
	assert.Empty(t, mp.LoadSpecCalledWithArgs, "manifest must not be routed to the resource provider")
}

func TestImportIDs(t *testing.T) {
	parse := func(content string) *specs.Spec {
		raw := &specs.RawSpec{Data: []byte(content)}
		spec, err := raw.Parse()
		require.NoError(t, err)
		return spec
	}

	p := New(testutils.NewMockProvider(nil, nil)).(*project)
	p.sourceIndex = map[string]SourceLocation{
		"event-stream-source:legacy": {File: "sources.yaml"},
		// Same id in another file, so local_id must not resolve to it.
		"category:legacy":    {File: "categories.yaml"},
		"category:elsewhere": {File: "categories.yaml"},
	}
	p.specs = map[string]*specs.Spec{
		"plain.yaml": parse("version: rudder/v1\nkind: Source\nmetadata:\n  name: plain\nspec: {}\n"),
		"sources.yaml": parse(`version: rudder/v1
kind: Source
metadata:
  name: sources
  import:
    workspaces:
      - workspace_id: ws-2
        resources:
          - urn: "event-stream-source:my-src"
            remote_id: inline-2
      - workspace_id: ws-1
        resources:
          - urn: "event-stream-source:my-src"
            remote_id: inline-1
          - local_id: legacy
            remote_id: legacy-1
          - local_id: elsewhere
            remote_id: dropped
spec: {}
`),
	}
	require.NoError(t, p.importManifestProvider.LoadSpec("import-manifest.yaml", parse(importManifestYAML)))

	assert.Equal(t, map[string][]ImportID{
		"event-stream-source:my-src": {
			{WorkspaceID: "ws-1", RemoteID: "rid-1"}, // the manifest wins over inline-1
			{WorkspaceID: "ws-2", RemoteID: "inline-2"},
		},
		"event-stream-source:legacy": {{WorkspaceID: "ws-1", RemoteID: "legacy-1"}},
	}, p.ImportIDs())
}

// Several broken specs must always stop the load at the same one.
func TestProject_Load_StopsAtTheFirstBrokenSpecByPath(t *testing.T) {
	broken := make(map[string]*specs.RawSpec)
	for _, name := range []string{"a", "b", "c", "d", "e", "f"} {
		broken[name+".yaml"] = &specs.RawSpec{Data: []byte("version: rudder/v1\nkind: Source\nmetadata:\n  name: " + name + "\nspec:\n  a: b\n")}
	}

	for range 10 {
		provider := testutils.NewMockProvider(nil, nil)
		provider.MatchPatterns = []rules.MatchPattern{{Kind: "Source", Version: "rudder/v1"}}
		provider.LoadSpecErr = errors.New("broken")

		err := New(provider, WithLoader(&manifestWiringLoader{specs: broken})).Load("dummy")
		require.ErrorContains(t, err, "loading spec a.yaml")
	}
}
