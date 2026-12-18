package destination

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ttypes "github.com/rudderlabs/rudder-iac/cli/internal/providers/transformations/types"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources/state"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer/planner"
)

func destinationOp(opType planner.OperationType, id, transformationID string) *planner.Operation {
	data := &DestinationResource{ID: id, Type: "webhook"}
	if transformationID != "" {
		data.Transformation = createTransformationRef(resources.URN(transformationID, ttypes.TransformationResourceType))
	}
	return &planner.Operation{
		Type:     opType,
		Resource: resources.NewResource(id, DestinationResourceType, resources.ResourceData{}, nil, resources.WithRawData(data)),
	}
}

func transformationOp(opType planner.OperationType, id string) *planner.Operation {
	return &planner.Operation{Type: opType, Resource: transformationGraphResource(id)}
}

func TestCheckPlanRefusesLinkToTransformationCreatedInSameApply(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		ops         []*planner.Operation
		wantRefused []string
		wantAllowed []string
	}{
		{
			name: "new destination linked to a new transformation",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-1"),
				destinationOp(planner.Create, "dest-1", "tx-1"),
			},
			wantRefused: []string{"destination:dest-1 links #transformation:tx-1"},
		},
		{
			name: "existing destination switched to a new transformation",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-2"),
				destinationOp(planner.Update, "dest-1", "tx-2"),
			},
			wantRefused: []string{"destination:dest-1 links #transformation:tx-2"},
		},
		{
			name: "imported destination linked to a new transformation",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-1"),
				destinationOp(planner.Import, "dest-1", "tx-1"),
			},
			wantRefused: []string{"destination:dest-1 links #transformation:tx-1"},
		},
		{
			name: "every refused destination is named",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-1"),
				transformationOp(planner.Create, "tx-2"),
				destinationOp(planner.Create, "dest-1", "tx-1"),
				destinationOp(planner.Update, "dest-2", "tx-2"),
			},
			wantRefused: []string{
				"destination:dest-1 links #transformation:tx-1",
				"destination:dest-2 links #transformation:tx-2",
			},
		},
		{
			name: "only the destination linked to the new transformation is named",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-1"),
				transformationOp(planner.Update, "tx-2"),
				destinationOp(planner.Create, "dest-1", "tx-1"),
				destinationOp(planner.Create, "dest-2", "tx-2"),
			},
			wantRefused: []string{"destination:dest-1 links #transformation:tx-1"},
			wantAllowed: []string{"destination:dest-2"},
		},
		{
			name: "destination linked to a transformation updated in the same apply",
			ops: []*planner.Operation{
				transformationOp(planner.Update, "tx-1"),
				destinationOp(planner.Create, "dest-1", "tx-1"),
			},
		},
		{
			name: "destination linked to a transformation imported in the same apply",
			ops: []*planner.Operation{
				transformationOp(planner.Import, "tx-1"),
				destinationOp(planner.Create, "dest-1", "tx-1"),
			},
		},
		{
			name: "destination linked to a transformation the plan leaves alone",
			ops: []*planner.Operation{
				destinationOp(planner.Update, "dest-1", "tx-1"),
			},
		},
		{
			name: "destination without a transformation",
			ops: []*planner.Operation{
				transformationOp(planner.Create, "tx-1"),
				destinationOp(planner.Create, "dest-1", ""),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := NewProvider(nil, nil).CheckPlan(context.Background(), &planner.Plan{Operations: tt.ops}, state.EmptyState())

			if len(tt.wantRefused) == 0 {
				assert.NoError(t, err)
				return
			}
			require.Error(t, err)
			for _, refused := range tt.wantRefused {
				assert.ErrorContains(t, err, refused)
			}
			for _, allowed := range tt.wantAllowed {
				assert.NotContains(t, err.Error(), allowed)
			}
			assert.ErrorContains(t, err, "leave a new destination's transformation unset, and keep an existing destination's current one")
		})
	}
}

// config-backend refuses to move a destination to a lower definition version,
// so the plan refuses it before any operation runs. A higher version is an
// upgrade the server performs.
func TestCheckPlanRefusesDefinitionDowngrade(t *testing.T) {
	t.Parallel()

	update := func(id string, version int64) *planner.Operation {
		data := &DestinationResource{ID: id, Type: "customerio_audience", DefinitionVersion: version}
		return &planner.Operation{
			Type:     planner.Update,
			Resource: resources.NewResource(id, DestinationResourceType, resources.ResourceData{}, nil, resources.WithRawData(data)),
		}
	}
	remote := func(versions map[string]int64) *state.State {
		st := state.EmptyState()
		for id, version := range versions {
			st.AddResource(&state.ResourceState{
				ID:       id,
				Type:     DestinationResourceType,
				InputRaw: &DestinationResource{ID: id, Type: "customerio_audience", DefinitionVersion: version},
			})
		}
		return st
	}

	t.Run("lower version is refused", func(t *testing.T) {
		t.Parallel()
		err := NewProvider(nil, nil).CheckPlan(context.Background(),
			&planner.Plan{Operations: []*planner.Operation{update("cio", 1), update("other", 2)}},
			remote(map[string]int64{"cio": 2, "other": 2}))
		require.Error(t, err)
		assert.ErrorContains(t, err, "destination:cio: the spec sets definition_version 1, but the remote destination has version 2")
		assert.NotContains(t, err.Error(), "destination:other")
	})

	t.Run("higher version is an upgrade", func(t *testing.T) {
		t.Parallel()
		err := NewProvider(nil, nil).CheckPlan(context.Background(),
			&planner.Plan{Operations: []*planner.Operation{update("cio", 2)}},
			remote(map[string]int64{"cio": 1}))
		assert.NoError(t, err)
	})
}
