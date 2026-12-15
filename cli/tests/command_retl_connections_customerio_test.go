package tests

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
)

const (
	customerioAudienceConnectionExternalID = "customers-to-customerio-audience"
	customerioAudienceDestinationID        = "e2e-retl-customerio-audience"
	customerioObjectConnectionExternalID   = "customers-to-customerio"
	customerioObjectDestinationID          = "e2e-retl-customerio"
)

type customerioAudienceWant struct {
	everyMinutes int
	mappings     []retlClient.Mapping
	enabled      bool
	audienceID   int
}

// TestRETLConnectionsCustomerioAudience drives a rETL connection to a
// customerio_audience destination: mirror sync, one identifier and an
// audience_id in destination_config. destination_config is immutable, so the
// last case checks an apply that changes audience_id is refused at plan time.
//
// Same gate as TestRETLConnectionsApply: RUN_RETL_E2E=1, with
// allowManagedResidue setting the experimental and unverified-destination
// flags the customerio_audience definition needs.
func TestRETLConnectionsCustomerioAudience(t *testing.T) {
	if os.Getenv("RUN_RETL_E2E") != "1" {
		t.Skip("set RUN_RETL_E2E=1; this suite applies to a live workspace")
	}
	allowManagedResidue(t)

	executor, err := NewCmdExecutor("")
	require.NoError(t, err)

	projectDir := filepath.Join("testdata", "retl_connections_customerio")
	credentials := filepath.Join(projectDir, "credentials.vars.yaml")

	out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
	require.NoError(t, err, "destroy failed: %s", out)

	t.Cleanup(func() {
		out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
		assert.NoError(t, err, "cleanup destroy failed: %s", out)
	})

	want := customerioAudienceWant{
		everyMinutes: 30,
		mappings:     []retlClient.Mapping{{From: "email", To: "email"}},
		enabled:      true,
		audienceID:   12345,
	}

	t.Run("apply create", func(t *testing.T) {
		applyRETLProject(t, executor, filepath.Join(projectDir, "create"), credentials)
		assertCustomerioAudienceConnection(t, want)
	})

	// Schedule, mappings and enabled are the updatable fields.
	want.everyMinutes, want.enabled = 60, false
	want.mappings = append(want.mappings, retlClient.Mapping{From: "first_name", To: "first_name"})
	var connectionID string
	t.Run("apply update", func(t *testing.T) {
		applyRETLProject(t, executor, filepath.Join(projectDir, "update"), credentials)
		connectionID = assertCustomerioAudienceConnection(t, want)
	})

	t.Run("re-apply does not re-create the connection", func(t *testing.T) {
		applyRETLProject(t, executor, filepath.Join(projectDir, "update"), credentials)
		assert.Equal(t, connectionID, assertCustomerioAudienceConnection(t, want), "the connection was re-created")
	})

	t.Run("changed audience_id is refused at plan time", func(t *testing.T) {
		out, err := executor.Execute(cliBinPath,
			"apply", "-l", filepath.Join(projectDir, "refused"), "--var-file", credentials, "--confirm=false")
		require.Error(t, err, "apply should have refused the audience_id change, got: %s", out)
		assert.Contains(t, string(out), "cannot update rETL connection config that is immutable")

		assert.Equal(t, connectionID, assertCustomerioAudienceConnection(t, want), "a refused apply must leave the connection untouched")
	})
}

// TestRETLConnectionsCustomerioObject covers the customerio (object) variant.
// It has its own gate, RUN_RETL_CUSTOMERIO_OBJECT_E2E=1, on top of
// RUN_RETL_E2E, because the backend path for object connections may be
// unreliable and must not fail the main rETL suite.
func TestRETLConnectionsCustomerioObject(t *testing.T) {
	if os.Getenv("RUN_RETL_E2E") != "1" {
		t.Skip("set RUN_RETL_E2E=1; this suite applies to a live workspace")
	}
	if os.Getenv("RUN_RETL_CUSTOMERIO_OBJECT_E2E") != "1" {
		t.Skip("set RUN_RETL_CUSTOMERIO_OBJECT_E2E=1; the customerio object backend path is not yet reliable")
	}
	allowManagedResidue(t)

	executor, err := NewCmdExecutor("")
	require.NoError(t, err)

	projectDir := filepath.Join("testdata", "retl_connections_customerio_object")
	credentials := filepath.Join(projectDir, "credentials.vars.yaml")

	out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
	require.NoError(t, err, "destroy failed: %s", out)

	t.Cleanup(func() {
		out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
		assert.NoError(t, err, "cleanup destroy failed: %s", out)
	})

	applyRETLProject(t, executor, filepath.Join(projectDir, "create"), credentials)

	matches := lo.Filter(managedRETLConnections(t), func(c retlClient.RETLConnection, _ int) bool {
		return c.ExternalID == customerioObjectConnectionExternalID
	})
	require.Len(t, matches, 1, "managed RETL connections claiming %q", customerioObjectConnectionExternalID)
	actual := matches[0]

	assert.True(t, actual.Enabled)
	assert.Equal(t, managedDestinationID(t, customerioObjectDestinationID), actual.DestinationID)
	assert.Equal(t, retlClient.SyncBehaviourUpsert, actual.SyncBehaviour)
	assert.Equal(t, []retlClient.Mapping{{From: "id", To: "id"}}, actual.Identifiers)
	// The backend may report the object top-level or inside destinationConfig.
	assert.True(t, actual.Object == "person" || bytes.Contains(actual.DestinationConfig, []byte(`"person"`)),
		"object person not reported: object=%q destinationConfig=%s", actual.Object, actual.DestinationConfig)
}

// assertCustomerioAudienceConnection reads the managed audience connection
// back, checks every field the fixture sets and returns its server id.
func assertCustomerioAudienceConnection(t *testing.T, want customerioAudienceWant) string {
	t.Helper()

	matches := lo.Filter(managedRETLConnections(t), func(c retlClient.RETLConnection, _ int) bool {
		return c.ExternalID == customerioAudienceConnectionExternalID
	})
	require.Len(t, matches, 1, "managed RETL connections claiming %q", customerioAudienceConnectionExternalID)
	actual := matches[0]

	assert.Equal(t, want.enabled, actual.Enabled, "enabled did not follow the spec")
	assert.Equal(t, managedRETLSource(t, retlClient.TableSourceType, retlTableExternalID).ID, actual.SourceID, "connection is not on the managed source")
	assert.Equal(t, managedDestinationID(t, customerioAudienceDestinationID), actual.DestinationID, "connection is not on the managed destination")
	assert.Equal(t, retlClient.SyncBehaviourMirror, actual.SyncBehaviour)
	assert.Nil(t, actual.Event, "audience connections carry no event")
	assert.Empty(t, actual.Constants)
	assert.Empty(t, actual.CursorColumn)
	require.NotNil(t, actual.Schedule.EveryMinutes, "basic schedule came back without everyMinutes")
	assert.Equal(t, want.everyMinutes, *actual.Schedule.EveryMinutes, "schedule did not follow the spec")
	assert.Equal(t, []retlClient.Mapping{{From: "id", To: "id"}}, actual.Identifiers)
	assert.Equal(t, want.mappings, actual.Mappings)
	// The wire key is assumed to be audienceId; adjust if the backend differs.
	assert.JSONEq(t, fmt.Sprintf(`{"audienceId": %d}`, want.audienceID), string(actual.DestinationConfig))
	return actual.ID
}
