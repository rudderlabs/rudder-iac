// Package projectgraph renders a loaded project's resource graph and validation
// diagnostics as a stable JSON document for machine consumers — chiefly the
// VS Code extension, which owns none of the spec semantics itself and relies on
// this payload for every resource, relationship and error it displays.
package projectgraph

import (
	"cmp"
	"path/filepath"
	"slices"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
)

// SchemaVersion is the contract version of Payload. Consumers pin it and
// degrade when they see a version they do not know. Bump it on any change that
// is not purely additive.
const SchemaVersion = 1

// Payload is the complete machine-readable view of a loaded project.
type Payload struct {
	SchemaVersion int          `json:"schemaVersion"`
	CLIVersion    string       `json:"cliVersion"`
	Nodes         []Node       `json:"nodes"`
	Edges         []Edge       `json:"edges"`
	Cycle         []string     `json:"cycle,omitempty"`
	Diagnostics   []Diagnostic `json:"diagnostics"`
}

// Node is one resource in the graph, addressed by its URN.
//
// Data is the resource as the CLI resolved it: variables substituted, code
// files read, each reference replaced by the URN it points at, and fields
// defined as secret masked. File is relative to the project root.
//
// The keys in Data, and so Edge.Field, are not always the ones users write in
// YAML. Resources without a typed struct, such as the data catalog's, expose
// the keys of their state (datacatalog/state): categoryId, refToId, localId.
// Renaming one there changes this output and breaks its consumers.
type Node struct {
	URN         string         `json:"urn"`
	ID          string         `json:"id"`
	Type        string         `json:"type"`
	DisplayName string         `json:"displayName"`
	File        string         `json:"file,omitempty"`
	Line        int            `json:"line,omitempty"`
	Column      int            `json:"column,omitempty"`
	Import      []ImportID     `json:"import,omitempty"`
	Data        map[string]any `json:"data"`
}

// ImportID is a link the specs declare between a resource and an existing one
// in a workspace. It says what the files claim, not that the link was applied.
type ImportID struct {
	WorkspaceID string `json:"workspaceId"`
	RemoteID    string `json:"remoteId"`
}

// Edge is a dependency relation: From depends on To. Renderers that want data
// to flow left-to-right reverse it; the payload states the relation the graph
// actually holds rather than a presentation of it.
//
// Field is the dotted path in From's data that creates the relation, without
// list indexes. Two resources related through two fields get two edges.
type Edge struct {
	From  string `json:"from"`
	To    string `json:"to"`
	Field string `json:"field"`
}

// Diagnostic is a validation finding, flattened to what an editor needs to
// place a squiggle.
type Diagnostic struct {
	RuleID   string `json:"ruleId"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
	File     string `json:"file"`
	Line     int    `json:"line"`
	Column   int    `json:"column"`
}

// Location is where a URN is declared. It mirrors project.SourceLocation, kept
// separate so this package does not import project and invert the dependency.
type Location struct {
	File   string
	Line   int
	Column int
}

// Build assembles the payload. graph may be nil — a project whose syntax
// validation failed never reaches graph construction, and the diagnostics
// explaining why are still worth returning.
//
// root is the absolute project directory. Every path in the payload is reported
// relative to it, so checkouts in different places produce the same document.
//
// Output is fully sorted so that repeated runs over an unchanged project
// produce byte-identical JSON, which lets consumers cache on content.
func Build(
	graph *resources.Graph,
	diagnostics validation.Diagnostics,
	locations map[string]Location,
	imports map[string][]ImportID,
	cliVersion string,
	root string,
) (Payload, error) {
	payload := Payload{
		SchemaVersion: SchemaVersion,
		CLIVersion:    cliVersion,
		Nodes:         make([]Node, 0),
		Edges:         make([]Edge, 0),
		Diagnostics:   make([]Diagnostic, 0, len(diagnostics)),
	}

	relative := func(path string) string { return relativeTo(root, path) }

	for _, d := range diagnostics {
		payload.Diagnostics = append(payload.Diagnostics, Diagnostic{
			RuleID:   d.RuleID,
			Severity: d.Severity.String(),
			Message:  relativeMessage(root, d.Message),
			File:     relative(d.File),
			Line:     d.Position.Line,
			Column:   d.Position.Column,
		})
	}

	slices.SortFunc(payload.Diagnostics, func(a, b Diagnostic) int {
		return cmp.Or(
			cmp.Compare(a.File, b.File),
			cmp.Compare(a.Line, b.Line),
			cmp.Compare(a.Column, b.Column),
			cmp.Compare(a.RuleID, b.RuleID),
			cmp.Compare(a.Message, b.Message),
		)
	})

	if graph == nil {
		return payload, nil
	}

	for urn, resource := range graph.Resources() {
		data, fields, err := resourceData(resource, relative)
		if err != nil {
			return Payload{}, err
		}

		node := Node{
			URN:         urn,
			ID:          resource.ID(),
			Type:        resource.Type(),
			DisplayName: displayName(resource.ID(), data),
			Import:      imports[urn],
			Data:        data,
		}

		if loc, ok := locations[urn]; ok {
			node.File = relative(loc.File)
			node.Line = loc.Line
			node.Column = loc.Column
		}

		payload.Nodes = append(payload.Nodes, node)

		for _, dependency := range graph.GetDependencies(urn) {
			if len(fields[dependency]) == 0 {
				payload.Edges = append(payload.Edges, Edge{From: urn, To: dependency, Field: impliedFields[resource.Type()]})
				continue
			}
			for field := range fields[dependency] {
				payload.Edges = append(payload.Edges, Edge{From: urn, To: dependency, Field: field})
			}
		}
	}

	slices.SortFunc(payload.Nodes, func(a, b Node) int { return cmp.Compare(a.URN, b.URN) })
	slices.SortFunc(payload.Edges, func(a, b Edge) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Field, b.Field))
	})

	// DetectCycles signals a cycle by returning BOTH the path and a non-nil
	// error describing it, so the path is what we want on the error branch.
	// Reported rather than propagated: a cycle makes apply impossible, but the
	// graph containing it is exactly what a reader needs in order to fix it.
	cycle, _ := graph.DetectCycles()
	payload.Cycle = cycle

	return payload, nil
}

// relativeTo reports path relative to root with forward slashes. A path that
// is empty or cannot be related to root is returned as it came.
func relativeTo(root, path string) string {
	if path == "" {
		return ""
	}
	relative, err := filepath.Rel(root, path)
	if err != nil {
		return path
	}
	return filepath.ToSlash(relative)
}

// relativeMessage removes root from the paths a message quotes, and leaves paths
// that only contain it, such as /backup/work when root is /work.
//
// ponytail: a space or bracket before root counts as the start of a path, so a
// folder name ending in one is misread. Fixing that needs structured messages.
func relativeMessage(root, message string) string {
	const (
		opening = " \t\n\"'`([{<=:,"
		closing = " \t\n\"'`)]}>:,;"
	)
	separator := string(filepath.Separator)
	if root == "" || strings.HasSuffix(root, separator) {
		return message // no root, or the filesystem root: no prefix worth removing
	}

	var out strings.Builder
	for start := 0; ; {
		at := strings.Index(message[start:], root)
		if at < 0 {
			out.WriteString(message[start:])
			return out.String()
		}
		at += start
		end := at + len(root)
		out.WriteString(message[start:at])

		opens := at == 0 || strings.IndexByte(opening, message[at-1]) >= 0
		switch {
		case opens && strings.HasPrefix(message[end:], separator):
			end += len(separator)
		case opens && (end == len(message) || strings.IndexByte(closing, message[end]) >= 0):
			out.WriteString(".")
		default:
			out.WriteString(root)
		}
		start = end
	}
}

// displayName prefers a human-facing name from the resource's data, falling
// back to the id, which every resource has.
func displayName(id string, data map[string]any) string {
	for _, key := range []string{"name", "display_name", "displayName"} {
		if v, ok := data[key]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	return id
}
