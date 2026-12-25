package projectgraph_test

import (
	"testing"

	"github.com/rudderlabs/rudder-iac/cli/internal/projectgraph"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/pathindex"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const root = "/work/project"

func build(t *testing.T, graph *resources.Graph, diagnostics validation.Diagnostics, locations map[string]projectgraph.Location) projectgraph.Payload {
	t.Helper()
	payload, err := projectgraph.Build(graph, diagnostics, locations, nil, "1.2.3", root)
	require.NoError(t, err)
	return payload
}

func TestBuild_NilGraphStillReportsDiagnostics(t *testing.T) {
	diagnostics := validation.Diagnostics{{
		RuleID:   "project/spec-syntax-parse-valid",
		Severity: rules.Error,
		Message:  "failed to parse " + root + "/events.yaml",
		File:     root + "/events.yaml",
		Position: pathindex.Position{Line: 3, Column: 1},
	}}

	payload := build(t, nil, diagnostics, nil)

	assert.Equal(t, projectgraph.Payload{
		SchemaVersion: projectgraph.SchemaVersion,
		CLIVersion:    "1.2.3",
		Nodes:         []projectgraph.Node{},
		Edges:         []projectgraph.Edge{},
		Diagnostics: []projectgraph.Diagnostic{{
			RuleID:   "project/spec-syntax-parse-valid",
			Severity: "error",
			Message:  "failed to parse events.yaml",
			File:     "events.yaml",
			Line:     3,
			Column:   1,
		}},
	}, payload)
}

func TestBuild_NodesEdgesAndLocations(t *testing.T) {
	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("signup", "event", resources.ResourceData{"name": "Signup"}, []string{}))
	graph.AddResource(resources.NewResource("email", "property", resources.ResourceData{}, []string{}))
	graph.AddDependency("event:signup", "property:email")

	locations := map[string]projectgraph.Location{
		"event:signup": {File: root + "/events.yaml", Line: 7, Column: 5},
	}

	payload := build(t, graph, nil, locations)

	assert.Equal(t, []projectgraph.Node{
		{
			URN:         "event:signup",
			ID:          "signup",
			Type:        "event",
			DisplayName: "Signup",
			File:        "events.yaml",
			Line:        7,
			Column:      5,
			Data:        map[string]any{"name": "Signup"},
		},
		{
			// No location entry and no name: falls back to the id, no position.
			URN:         "property:email",
			ID:          "email",
			Type:        "property",
			DisplayName: "email",
			Data:        map[string]any{},
		},
	}, payload.Nodes)

	assert.Equal(t, []projectgraph.Edge{
		{From: "event:signup", To: "property:email"},
	}, payload.Edges)
}

// Consumers cache on content, so the same project must always serialise
// identically regardless of Go's map iteration order.
func TestBuild_OutputIsDeterministic(t *testing.T) {
	construct := func() projectgraph.Payload {
		graph := resources.NewGraph()
		for _, id := range []string{"zulu", "alpha", "mike"} {
			graph.AddResource(resources.NewResource(id, "event", resources.ResourceData{}, []string{}))
		}
		graph.AddResource(resources.NewResource("tp", "tracking-plan", resources.ResourceData{
			"second": resources.PropertyRef{URN: "event:alpha"},
			"first":  resources.PropertyRef{URN: "event:alpha"},
			"other":  resources.PropertyRef{URN: "event:zulu"},
		}, []string{}))
		graph.AddDependencies("tracking-plan:tp", []string{"event:zulu", "event:alpha", "event:mike"})
		return build(t, graph, nil, nil)
	}

	first := construct()
	for range 20 {
		require.Equal(t, first, construct())
	}

	assert.Equal(t, []projectgraph.Edge{
		{From: "tracking-plan:tp", To: "event:alpha", Field: "first"},
		{From: "tracking-plan:tp", To: "event:alpha", Field: "second"},
		{From: "tracking-plan:tp", To: "event:mike"},
		{From: "tracking-plan:tp", To: "event:zulu", Field: "other"},
	}, first.Edges)
}

func TestBuild_ReportsCycleWithoutDroppingTheGraph(t *testing.T) {
	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("a", "event", resources.ResourceData{}, []string{}))
	graph.AddResource(resources.NewResource("b", "event", resources.ResourceData{}, []string{}))
	graph.AddDependency("event:a", "event:b")
	graph.AddDependency("event:b", "event:a")

	payload := build(t, graph, nil, nil)

	assert.Equal(t, []string{"event:a", "event:b", "event:a"}, payload.Cycle)
	assert.Len(t, payload.Nodes, 2, "the graph is still returned so the reader can see the cycle")
}

func TestBuild_DisplayNamePrefersNameOverID(t *testing.T) {
	for _, tc := range []struct {
		name     string
		data     resources.ResourceData
		expected string
	}{
		{"name wins", resources.ResourceData{"name": "Signup"}, "Signup"},
		{"snake case display_name", resources.ResourceData{"display_name": "Sign Up"}, "Sign Up"},
		{"camel case displayName", resources.ResourceData{"displayName": "Sign Up"}, "Sign Up"},
		{"empty name falls back to id", resources.ResourceData{"name": ""}, "signup"},
		{"non-string name falls back to id", resources.ResourceData{"name": 42}, "signup"},
		{"no name at all", resources.ResourceData{}, "signup"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			graph := resources.NewGraph()
			graph.AddResource(resources.NewResource("signup", "event", tc.data, []string{}))

			payload := build(t, graph, nil, nil)

			require.Len(t, payload.Nodes, 1)
			assert.Equal(t, tc.expected, payload.Nodes[0].DisplayName)
		})
	}
}

type typedResource struct {
	ID          string
	DisplayName string
	Parent      *resources.PropertyRef
	Tagged      string `mapstructure:"renamed"`
	Omitted     string `mapstructure:"omitted,omitempty"`
	Internal    string `json:"-" mapstructure:"-"`
	File        string `json:"-" mapstructure:"-" projectpath:"file"`
	Config      map[string]any
}

func TestBuild_TypedResourceData(t *testing.T) {
	ref := &resources.PropertyRef{URN: "parent:p"}
	apiKey := secret.New("super-secret-value")

	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("p", "parent", resources.ResourceData{}, nil))
	graph.AddResource(resources.NewResource("child", "child", resources.ResourceData{}, nil,
		resources.WithRawData(&typedResource{
			ID:          "child",
			DisplayName: "Child",
			Parent:      ref,
			Tagged:      "tagged",
			Internal:    "internal",
			File:        root + "/code/child.js",
			Config: map[string]any{
				"api_key": &apiKey,
				"items":   []any{map[string]any{"parent": *ref}, map[string]any{"parent": ref}},
			},
		}),
	))

	payload := build(t, graph, nil, nil)

	require.Len(t, payload.Nodes, 2)
	assert.Equal(t, projectgraph.Node{
		URN:         "child:child",
		ID:          "child",
		Type:        "child",
		DisplayName: "Child",
		Data: map[string]any{
			"id":           "child",
			"display_name": "Child",
			"parent":       "parent:p",
			"renamed":      "tagged",
			"file":         "code/child.js",
			"config": map[string]any{
				"api_key": "****alue",
				"items":   []any{map[string]any{"parent": "parent:p"}, map[string]any{"parent": "parent:p"}},
			},
		},
	}, payload.Nodes[0])

	assert.Equal(t, []projectgraph.Edge{
		{From: "child:child", To: "parent:p", Field: "config.items.parent"},
		{From: "child:child", To: "parent:p", Field: "parent"},
	}, payload.Edges)
}

func TestBuild_SortsDiagnostics(t *testing.T) {
	at := func(file string, line int, rule, message string, column ...int) validation.Diagnostic {
		return validation.Diagnostic{RuleID: rule, Severity: rules.Error, Message: message, File: file, Position: pathindex.Position{Line: line, Column: append(column, 0)[0]}}
	}

	payload := build(t, nil, validation.Diagnostics{
		at(root+"/b.yaml", 1, "r1", "m"),
		at(root+"/a.yaml", 2, "r1", "m", 9),
		at(root+"/a.yaml", 2, "r2", "m", 3),
		at("", 0, "load", "lstat "+root+": no such file"),
		at("", 0, "load", "open /backup"+root+"/a.yaml or \""+root+"/a.yaml\""),
		at(root+"/a.yaml", 1, "r2", "m"),
		at(root+"/a.yaml", 1, "r1", "n"),
		at(root+"/a.yaml", 1, "r1", "m"),
		at("", 0, "load", "m"), // a load failure belongs to no file
	}, nil)

	assert.Equal(t, []projectgraph.Diagnostic{
		{RuleID: "load", Severity: "error", Message: "lstat .: no such file"},
		{RuleID: "load", Severity: "error", Message: "m"},
		{RuleID: "load", Severity: "error", Message: "open /backup/work/project/a.yaml or \"a.yaml\""},
		{RuleID: "r1", Severity: "error", Message: "m", File: "a.yaml", Line: 1},
		{RuleID: "r1", Severity: "error", Message: "n", File: "a.yaml", Line: 1},
		{RuleID: "r2", Severity: "error", Message: "m", File: "a.yaml", Line: 1},
		{RuleID: "r2", Severity: "error", Message: "m", File: "a.yaml", Line: 2, Column: 3},
		{RuleID: "r1", Severity: "error", Message: "m", File: "a.yaml", Line: 2, Column: 9},
		{RuleID: "r1", Severity: "error", Message: "m", File: "b.yaml", Line: 1},
	}, payload.Diagnostics)
}

// A secret that cannot be masked must stop the output, wherever it is nested.
func TestBuild_FailsWhenASecretCannotBeMasked(t *testing.T) {
	bad := secret.New("super-secret-value", secret.WithVariableName("not a variable"))

	graph := resources.NewGraph()
	graph.AddResource(resources.NewResource("child", "child", resources.ResourceData{}, nil,
		resources.WithRawData(&typedResource{Config: map[string]any{"keys": []any{&bad}}}),
	))

	_, err := projectgraph.Build(graph, nil, nil, nil, "1.2.3", root)

	require.ErrorContains(t, err, "field config.keys")
	assert.NotContains(t, err.Error(), "super-secret-value")
}

func TestBuild_RemovesTheRootFromMessages(t *testing.T) {
	for _, tc := range []struct{ name, root, message, want string }{
		{"file under root", "/work", "open /work/a.yaml: denied", "open a.yaml: denied"},
		{"several", "/work", "/work/a.yaml and '/work/b.yaml'", "a.yaml and 'b.yaml'"},
		{"root before a colon", "/work", "lstat /work: no such file", "lstat .: no such file"},
		{"quoted root", "/work", `cannot read "/work"`, `cannot read "."`},
		{"root at the end", "/work", "walking /work", "walking ."},
		{"root inside another path", "/work", "open /backup/work/a.yaml", "open /backup/work/a.yaml"},
		{"after a symbol in a name", "/work", "open /backup+/work/a.yaml", "open /backup+/work/a.yaml"},
		{"longer sibling", "/work", "open /work-old/a.yaml", "open /work-old/a.yaml"},
		{"filesystem root", "/", "see https://example.com or /a.yaml", "see https://example.com or /a.yaml"},
		{"no root", "", "open /work/a.yaml", "open /work/a.yaml"},
		{"invalid UTF-8", "/work-\xff", "lstat /work-\xff: no such file", "lstat .: no such file"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			payload, err := projectgraph.Build(nil, validation.Diagnostics{{Severity: rules.Error, Message: tc.message}}, nil, nil, "1.2.3", tc.root)

			require.NoError(t, err)
			assert.Equal(t, tc.want, payload.Diagnostics[0].Message)
		})
	}
}
