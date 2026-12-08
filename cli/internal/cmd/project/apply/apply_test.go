package apply

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrintWorkspaceBannerEU(t *testing.T) {
	var output bytes.Buffer
	ui.SetWriter(&output)
	t.Cleanup(ui.RestoreWriter)

	printWorkspaceBanner(&client.Workspace{ID: "ws-123", Name: "Acme EU", Region: "EU"}, client.BASE_URL_EU)
	assert.Contains(t, output.String(), "Region: EU")
	assert.Contains(t, output.String(), "API: "+client.BASE_URL_EU)
}

func TestPrintWorkspaceBannerDefaultAndOverride(t *testing.T) {
	for _, tc := range []struct {
		name, apiURL, expected string
	}{
		{"default", client.BASE_URL, ""},
		{"explicit override", "https://api.custom.test", "API: https://api.custom.test"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var output bytes.Buffer
			ui.SetWriter(&output)
			t.Cleanup(ui.RestoreWriter)

			printWorkspaceBanner(&client.Workspace{ID: "ws-123", Name: "Acme", Region: "US"}, tc.apiURL)
			assert.Contains(t, output.String(), "Workspace: Acme (ws-123)  Region: US")
			if tc.expected == "" {
				assert.NotContains(t, output.String(), "API:")
			} else {
				assert.Contains(t, output.String(), tc.expected)
			}
		})
	}
}

func TestPrintWorkspaceBannerRedactsURLSecrets(t *testing.T) {
	var output bytes.Buffer
	ui.SetWriter(&output)
	t.Cleanup(ui.RestoreWriter)

	printWorkspaceBanner(&client.Workspace{ID: "ws-123", Name: "Acme", Region: "EU"}, "https://user:password@api.custom.test/secret?token=abc#fragment")
	assert.Contains(t, output.String(), "API: https://api.custom.test")
	assert.Contains(t, output.String(), "API: https://api.custom.test/secret")
	for _, secret := range []string{"user", "password", "token=abc", "fragment"} {
		assert.NotContains(t, output.String(), secret)
	}
}

func TestPrintWorkspaceBannerOmitsEmptyRegion(t *testing.T) {
	var output bytes.Buffer
	ui.SetWriter(&output)
	t.Cleanup(ui.RestoreWriter)
	printWorkspaceBanner(&client.Workspace{ID: "ws-123", Name: "Acme"}, client.BASE_URL)
	assert.Equal(t, "Workspace: Acme (ws-123)\n", output.String())
}

func TestApplyWithOverrideFetchesWorkspaceOnce(t *testing.T) {
	var workspaceCalls int
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/workspace" {
			workspaceCalls++
			_, _ = w.Write([]byte(`{"workspace":{"id":"ws-123","name":"Acme","region":"EU"}}`))
			return
		}
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"message":"fake API failure"}`))
	}))
	t.Cleanup(server.Close)
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	testutils.SetConfig(t, "apiURL", server.URL)
	testutils.SetConfig(t, "auth.accessToken", "fake-token")
	var output bytes.Buffer
	ui.SetWriter(&output)
	t.Cleanup(ui.RestoreWriter)

	err := telemetrytest.Execute(NewCmdApply(), nil, []string{"--location", t.TempDir(), "--confirm=false"})
	require.Error(t, err)
	assert.Equal(t, 1, workspaceCalls)
	assert.Contains(t, output.String(), "Region: EU")
}

func TestApplyTracksRunFailureAsErrored(t *testing.T) {
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	testutils.UseFakeAPI(t)
	calls := telemetrytest.Record(t)
	location := t.TempDir()

	err := telemetrytest.Execute(NewCmdApply(), nil, []string{"--location", location, "--confirm=false"})

	require.Error(t, err)
	assert.Equal(t, []telemetrytest.Call{{
		Command: "apply",
		Errored: true,
		Extras: []telemetry.KV{
			{K: "location", V: location},
			{K: "dryRun", V: false},
			{K: "confirm", V: false},
			{K: "json", V: false},
		},
	}}, *calls)
}

// Under --json stdout is one JSON document and nothing else. The banner goes to
// stderr, and a run that fails before it has a plan says so in the document
// rather than looking like a run with nothing to change.
func TestApplyJSONWritesOnlyTheDocumentToStdout(t *testing.T) {
	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)

	// Stands in for the process stdout that the ui package writes to, so a print
	// made during the run is visible to the assertions below. RestoreWriter keeps
	// one slot, and the command uses it, so the writer is reset by hand here.
	processStdout := &bytes.Buffer{}
	ui.SetWriter(processStdout)
	t.Cleanup(func() { ui.SetWriter(os.Stdout) })

	cmd := NewCmdApply()
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	err := telemetrytest.Execute(cmd, nil, []string{"--location", t.TempDir(), "--json", "--dry-run"})
	require.Error(t, err, "the fake API fails the remote load")

	var doc struct {
		Plan    *json.RawMessage `json:"plan"`
		Results []any            `json:"results"`
		Error   string           `json:"error"`
	}
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &doc), "stdout must be a single JSON document, got:\n%s", stdout)
	assert.Nil(t, doc.Plan, "a failure before planning has no plan")
	assert.NotEmpty(t, doc.Error)
	assert.Empty(t, doc.Results)

	assert.Empty(t, processStdout.String(), "ui prints must not reach the process stdout")
	assert.NotContains(t, stdout.String(), "Workspace:")
	assert.Contains(t, stderr.String(), "Workspace:")
}

// The JSON reporter declines every confirmation, so --json alone would plan,
// apply nothing and exit 0.
func TestApplyJSONNeedsDryRunOrConfirmFalse(t *testing.T) {
	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)

	err := telemetrytest.Execute(NewCmdApply(), nil, []string{"--location", t.TempDir(), "--json"})

	assert.ErrorContains(t, err, "--json needs --dry-run")
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) { return 0, errors.New("stdout closed") }

// A document that cannot be written must fail the command. Exiting 0 would
// leave the caller with no document, or a truncated one, and no error to see.
func TestApplyJSONFailsWhenTheDocumentCannotBeWritten(t *testing.T) {
	testutils.UseFakeAPI(t)
	calls := telemetrytest.Record(t)

	cmd := NewCmdApply()
	cmd.SetOut(failingWriter{})
	cmd.SetErr(&bytes.Buffer{})

	err := telemetrytest.Execute(cmd, nil, []string{"--location", t.TempDir(), "--json", "--dry-run"})

	assert.ErrorContains(t, err, "stdout closed")
	require.Len(t, *calls, 1)
	assert.True(t, (*calls)[0].Errored)
}
