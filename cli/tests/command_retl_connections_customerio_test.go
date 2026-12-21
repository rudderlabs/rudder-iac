package tests

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/tests/helpers"
)

const (
	customerioAudienceConnectionExternalID       = "customers-to-customerio-audience"
	customerioAudienceDestinationID              = "e2e-retl-customerio-audience"
	customerioAudienceInlineConnectionExternalID = "customers-to-customerio-audience-inline"
	customerioAudienceInlineDestinationID        = "e2e-retl-customerio-audience-inline"
	customerioObjectConnectionExternalID         = "customers-to-customerio"
	customerioObjectDestinationID                = "e2e-retl-customerio"
)

type customerioAudienceWant struct {
	everyMinutes int
	mappings     []retlClient.Mapping
	enabled      bool
	audienceID   int
}

// TestRETLConnectionsCustomerioAudience drives a rETL connection to a
// customerio_audience destination: mirror sync, one identifier and an
// audience_id in destination_config. The create, update and refused fixtures
// are definition version 2 and link a DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY
// account through rudder_account_id from the start, so the connection's
// /setup call proves the account's credentials reach
// Customer.io. destination_config is immutable, so one case checks an apply
// that changes audience_id is refused at plan time. The last case imports an
// unmanaged account, destination and connection with `import workspace` and
// adopts them.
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

	// The Customer.io credentials come from the environment, which CI fills
	// from repository secrets. /setup refuses an audience id that is not a
	// manual segment in that Customer.io workspace, so the suite lists the
	// workspace's segments and uses two existing manual ones. It creates only
	// the shortfall, and never deletes a segment. Both reach the
	// fixtures through a var file written to the test's temp dir.
	cio := customerioAudienceEnv(t)
	segments := ensureManualSegments(t, cio)
	segmentA, segmentB := segments[0], segments[1]
	varFiles := []string{credentials, writeVarFile(t, map[string]any{
		"CUSTOMERIO_AUDIENCE_SITE_ID":     cio.siteID,
		"CUSTOMERIO_AUDIENCE_API_KEY":     cio.apiKey,
		"CUSTOMERIO_AUDIENCE_APP_API_KEY": cio.appAPIKey,
		"CUSTOMERIO_AUDIENCE_REGION":      cio.region,
		"CUSTOMERIO_AUDIENCE_SEGMENT_A":   segmentA,
		"CUSTOMERIO_AUDIENCE_SEGMENT_B":   segmentB,
	})}

	removeLeakedCustomerioImportSeeds(t)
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
		audienceID:   segmentA,
	}

	// Version 1 keeps the inline keys, so a project written before accounts
	// existed must converge after an upgrade. Its connection's /setup call
	// reads the inline credentials, the path the linked flow below does not
	// take. The inline project has its own destination and connection ids and
	// is destroyed before the linked flow starts.
	t.Run("inline destination and connection converge", func(t *testing.T) {
		inlineDir := filepath.Join(projectDir, "inline")
		t.Cleanup(func() {
			out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
			assert.NoError(t, err, "destroying the inline project failed: %s", out)
		})

		applyCustomerioProject(t, executor, inlineDir, varFiles)
		assertCustomerioAudienceConnection(t, customerioAudienceInlineConnectionExternalID, customerioAudienceInlineDestinationID, want)
		assertOnlySecretsReapply(t, executor, inlineDir, varFiles)
	})

	t.Run("apply create", func(t *testing.T) {
		applyCustomerioProject(t, executor, filepath.Join(projectDir, "create"), varFiles)
		assertCustomerioAudienceConnection(t, customerioAudienceConnectionExternalID, customerioAudienceDestinationID, want)
	})

	// The linked destination carries no secret of its own. The Customer.io and
	// Postgres accounts do, and their secrets are write-only, so they show as
	// always re-applied; nothing else may be planned.
	t.Run("linked destination converges", func(t *testing.T) {
		assertOnlySecretsReapply(t, executor, filepath.Join(projectDir, "create"), varFiles)
	})

	// Schedule, mappings and enabled are the updatable fields.
	want.everyMinutes, want.enabled = 60, false
	want.mappings = append(want.mappings, retlClient.Mapping{From: "first_name", To: "first_name"})
	var connectionID string
	t.Run("apply update", func(t *testing.T) {
		applyCustomerioProject(t, executor, filepath.Join(projectDir, "update"), varFiles)
		connectionID = assertCustomerioAudienceConnection(t, customerioAudienceConnectionExternalID, customerioAudienceDestinationID, want)
	})

	t.Run("re-apply does not re-create the connection", func(t *testing.T) {
		applyCustomerioProject(t, executor, filepath.Join(projectDir, "update"), varFiles)
		assert.Equal(t, connectionID, assertCustomerioAudienceConnection(t, customerioAudienceConnectionExternalID, customerioAudienceDestinationID, want), "the connection was re-created")
	})

	t.Run("changed audience_id is refused at plan time", func(t *testing.T) {
		out, err := executor.Execute(cliBinPath,
			applyArgs(filepath.Join(projectDir, "refused"), varFiles, "--confirm=false")...)
		require.Error(t, err, "apply should have refused the audience_id change, got: %s", out)
		assert.Contains(t, string(out), "cannot update rETL connection config that is immutable")

		assert.Equal(t, connectionID, assertCustomerioAudienceConnection(t, customerioAudienceConnectionExternalID, customerioAudienceDestinationID, want), "a refused apply must leave the connection untouched")
	})

	t.Run("import workspace adopts a linked account, destination and connection", func(t *testing.T) {
		importCustomerioAudience(t, executor, filepath.Join(projectDir, "update"), varFiles, cio, segmentB)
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

// assertOnlySecretsReapply dry-runs the project and fails on any planned
// change other than the write-only secrets that re-apply on every run. Those
// are listed in a section of their own, so "No changes to apply" cannot be
// expected while the project holds a secret. Every other section of the plan
// reporter (cli/internal/syncer/reporters/plan.go) is pending work: the three
// "Importable resources" headings, including the secrets-only one, mean an
// import has not happened yet. The first read after an apply can be stale
// (DEX-731), so it polls as verifyNoChangesToApplyWithArgs does.
func assertOnlySecretsReapply(t *testing.T, executor *CmdExecutor, dir string, varFiles []string) {
	t.Helper()

	var (
		out []byte
		err error
		// "Importable resources" is a prefix of all three importable headings.
		sections = []string{"Importable resources", "New resources", "Updated resources", "Removed resources"}
		deadline = time.Now().Add(upstreamConsistencyTimeout)
	)
	converged := func() bool {
		return err == nil && !lo.SomeBy(sections, func(section string) bool {
			return strings.Contains(string(out), section)
		})
	}
	for {
		out, err = executor.Execute(cliBinPath, applyArgs(dir, varFiles, "--dry-run", "--confirm=false")...)
		if converged() || time.Now().After(deadline) {
			break
		}
		time.Sleep(upstreamConsistencyPollInterval)
	}

	require.NoError(t, err, "dry run failed: %s", out)
	for _, section := range sections {
		assert.NotContains(t, string(out), section, "the project did not converge: %s", out)
	}
}

// assertCustomerioAudienceConnection reads the managed audience connection
// back, checks every field the fixture sets and returns its server id.
func assertCustomerioAudienceConnection(t *testing.T, connectionExternalID, destinationExternalID string, want customerioAudienceWant) string {
	t.Helper()

	matches := lo.Filter(managedRETLConnections(t), func(c retlClient.RETLConnection, _ int) bool {
		return c.ExternalID == connectionExternalID
	})
	require.Len(t, matches, 1, "managed RETL connections claiming %q", connectionExternalID)
	actual := matches[0]

	assert.Equal(t, want.enabled, actual.Enabled, "enabled did not follow the spec")
	assert.Equal(t, managedRETLSource(t, retlClient.TableSourceType, retlTableExternalID).ID, actual.SourceID, "connection is not on the managed source")
	assert.Equal(t, managedDestinationID(t, destinationExternalID), actual.DestinationID, "connection is not on the managed destination")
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

// Names for the manual segments the suite creates when the Customer.io
// workspace has fewer than two. Existing manual segments are used under
// whatever name they have.
const (
	customerioAudienceSegmentA = "rudder-cli e2e audience A"
	customerioAudienceSegmentB = "rudder-cli e2e audience B"
)

// customerioAudienceCredentials are the Customer.io workspace the audience
// suite writes to. The values never reach a log.
type customerioAudienceCredentials struct {
	siteID, apiKey, appAPIKey, region string
}

// customerioAudienceEnv reads the Customer.io credentials from the
// environment and fails, naming every missing variable, when any is unset.
// The suite does not skip: a skipped live suite is indistinguishable from a
// passing one in CI.
func customerioAudienceEnv(t *testing.T) customerioAudienceCredentials {
	t.Helper()

	var missing []string
	get := func(name string) string {
		value := os.Getenv(name)
		if value == "" {
			missing = append(missing, name)
		}
		return value
	}
	creds := customerioAudienceCredentials{
		siteID:    get("CUSTOMERIO_AUDIENCE_SITE_ID"),
		apiKey:    get("CUSTOMERIO_AUDIENCE_API_KEY"),
		appAPIKey: get("CUSTOMERIO_AUDIENCE_APP_API_KEY"),
		region:    os.Getenv("CUSTOMERIO_AUDIENCE_REGION"),
	}
	if len(missing) > 0 {
		t.Fatalf("set %s to a Customer.io workspace's credentials to run this suite", strings.Join(missing, ", "))
	}
	if creds.region == "" {
		creds.region = "US"
	}
	return creds
}

// ensureManualSegments returns the ids of two manual segments in the
// Customer.io workspace: existing ones first, created only when the workspace
// has fewer than two.
func ensureManualSegments(t *testing.T, cio customerioAudienceCredentials) []int {
	t.Helper()

	baseURL, err := helpers.CustomerioAppAPIBaseURL(cio.region)
	require.NoError(t, err)

	ids, err := helpers.CustomerioSegments{BaseURL: baseURL, AppAPIKey: cio.appAPIKey}.EnsureManual(
		context.Background(),
		[]string{customerioAudienceSegmentA, customerioAudienceSegmentB},
		"Written by the rudder-cli e2e suite. Do not delete.",
	)
	require.NoError(t, err, "ensuring two Customer.io manual segments")
	return ids
}

// writeVarFile writes vars to a var file in the test's temp dir, readable by
// the owner only, since it may hold credentials.
func writeVarFile(t *testing.T, vars map[string]any) string {
	t.Helper()

	data, err := yaml.Marshal(vars)
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "customerio.vars.yaml")
	require.NoError(t, os.WriteFile(path, data, 0o600))
	return path
}

func applyArgs(dir string, varFiles []string, extra ...string) []string {
	args := []string{"apply", "-l", dir}
	for _, varFile := range varFiles {
		args = append(args, "--var-file", varFile)
	}
	return append(args, extra...)
}

func applyCustomerioProject(t *testing.T, executor *CmdExecutor, dir string, varFiles []string) {
	t.Helper()

	out, err := executor.Execute(cliBinPath, applyArgs(dir, varFiles, "--confirm=false")...)
	require.NoError(t, err, "apply %s failed: %s", dir, out)
}
