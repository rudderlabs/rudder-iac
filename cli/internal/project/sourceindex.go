package project

import (
	"cmp"
	"slices"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider"
)

// SourceLocation is the place in the project sources where a resource's URN is
// declared.
type SourceLocation struct {
	File   string
	Line   int
	Column int
}

// ImportID links a resource to the one it adopts in a workspace.
type ImportID struct {
	WorkspaceID string
	RemoteID    string
}

// SourceLocator exposes what a project's files say about each URN beyond the
// resource itself: where it is declared, and which remote IDs it is linked to.
//
// It is deliberately separate from [Project]: only read-only consumers that
// render the project back to a human (the editor graph command) need positions,
// so the main interface stays unchanged and every other implementation is
// unaffected. Callers type-assert for it.
type SourceLocator interface {
	SourceLocations() map[string]SourceLocation
	ImportIDs() map[string][]ImportID
}

// SourceLocations returns where each loaded URN is declared. It is empty until
// Load runs, and partial when some specs failed to parse.
func (p *project) SourceLocations() map[string]SourceLocation {
	return p.sourceIndex
}

// ImportIDs returns the workspace links written in the loaded specs, both inline
// under metadata.import and in import manifests, ordered by workspace.
//
// It reads the specs instead of the resource graph because a graph resource
// holds one link at most, and none from a manifest when no workspace is set.
func (p *project) ImportIDs() map[string][]ImportID {
	byWorkspace := make(map[string]map[string]string)
	add := func(urn, workspaceID, remoteID string) {
		if byWorkspace[urn] == nil {
			byWorkspace[urn] = make(map[string]string)
		}
		byWorkspace[urn][workspaceID] = remoteID
	}

	for path, spec := range p.specs {
		metadata, err := spec.CommonMetadata()
		if err != nil || metadata.Import == nil {
			continue
		}
		for _, workspace := range metadata.Import.Workspaces {
			for _, ids := range workspace.Resources {
				urn := ids.URN
				if urn == "" {
					urn = p.urnInFile(path, ids.LocalID)
				}
				if urn != "" {
					add(urn, workspace.WorkspaceID, ids.RemoteID)
				}
			}
		}
	}

	// Last, because a manifest overrides inline metadata when both name a URN.
	for _, workspace := range p.importManifestProvider.ImportManifest() {
		for _, ids := range workspace.Resources {
			add(ids.URN, workspace.WorkspaceID, ids.RemoteID)
		}
	}

	index := make(map[string][]ImportID, len(byWorkspace))
	for urn, links := range byWorkspace {
		for workspaceID, remoteID := range links {
			index[urn] = append(index[urn], ImportID{WorkspaceID: workspaceID, RemoteID: remoteID})
		}
		slices.SortFunc(index[urn], func(a, b ImportID) int { return cmp.Compare(a.WorkspaceID, b.WorkspaceID) })
	}
	return index
}

// urnInFile resolves the deprecated local_id form, which names a resource
// declared in the same file.
func (p *project) urnInFile(path, localID string) string {
	for urn, location := range p.sourceIndex {
		if _, id, _ := strings.Cut(urn, ":"); location.File == path && id == localID {
			return urn
		}
	}
	return ""
}

// buildSourceIndex maps every URN the provider can parse out of the loaded
// specs to the position where it is declared.
//
// Positions come from NearestPosition rather than PositionLookup because a URN
// whose exact JSON Pointer is absent from the index — a generated id, or one
// nested below what the walker records — still lands the reader on its closest
// enclosing node. An approximate position beats none.
func buildSourceIndex(p provider.SpecLoader, parsed map[string]*specs.RawSpec) map[string]SourceLocation {
	index := make(map[string]SourceLocation)

	for path, rawSpec := range parsed {
		spec := rawSpec.Parsed()
		if spec == nil {
			continue
		}

		// A spec the provider cannot parse already surfaces as a diagnostic;
		// here it simply contributes no positions.
		parsedSpec, err := p.ParseSpec(path, spec)
		if err != nil || parsedSpec == nil {
			continue
		}

		indexer, err := rawSpec.PathIndexer()
		if err != nil {
			continue
		}

		for _, entry := range parsedSpec.URNs {
			pos := indexer.NearestPosition(entry.JSONPointerPath)
			index[entry.URN] = SourceLocation{
				File:   path,
				Line:   pos.Line,
				Column: pos.Column,
			}
		}
	}

	return index
}
