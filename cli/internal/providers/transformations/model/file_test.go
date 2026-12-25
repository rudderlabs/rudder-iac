package model

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer/differ"
)

// Moving a code file changes nothing upstream, so it must not plan an update.
func TestFileStaysOutOfTheApplyDiff(t *testing.T) {
	graphOf := func(data any, resourceType string) *resources.Graph {
		graph := resources.NewGraph()
		graph.AddResource(resources.NewResource("x", resourceType, resources.ResourceData{}, nil, resources.WithRawData(data)))
		return graph
	}

	for _, tc := range []struct {
		name          string
		before, after any
	}{
		{"transformation", &TransformationResource{Code: "same", File: "old.js"}, &TransformationResource{Code: "same", File: "new.js"}},
		{"library", &LibraryResource{Code: "same", File: "old.js"}, &LibraryResource{Code: "same", File: "new.js"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diff := differ.ComputeDiff(graphOf(tc.before, tc.name), graphOf(tc.after, tc.name), differ.DiffOptions{})
			assert.Empty(t, diff.UpdatedResources)
		})
	}
}
