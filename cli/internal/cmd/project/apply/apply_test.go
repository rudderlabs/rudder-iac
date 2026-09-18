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
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/cmderrors"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/renderer"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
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

// hasWarnings reads summary.warnings out of a document the JSON renderer
// produced, so the two have to agree on that key. Rendering the input here
// rather than hand-writing the JSON is the point of the test: rename the field
// in validation/renderer, and this fails instead of warnings silently
// disappearing from stderr on every apply --json.
func TestHasWarningsTracksTheRenderedDocument(t *testing.T) {
	t.Parallel()

	render := func(t *testing.T, diagnostics validation.Diagnostics) []byte {
		t.Helper()
		var document bytes.Buffer
		require.NoError(t, renderer.NewJSONRenderer(&document).Render(diagnostics))
		return document.Bytes()
	}

	warning := validation.Diagnostic{
		RuleID:   "project/example",
		Severity: rules.Warning,
		Message:  "a warning the caller should see on stderr",
	}
	failure := validation.Diagnostic{
		RuleID:   "project/example",
		Severity: rules.Error,
		Message:  "an error, which the document carries on stdout",
	}

	assert.True(t, hasWarnings(render(t, validation.Diagnostics{warning})))
	assert.True(t, hasWarnings(render(t, validation.Diagnostics{failure, warning})))
	assert.False(t, hasWarnings(render(t, validation.Diagnostics{failure})))
	assert.False(t, hasWarnings(render(t, nil)))

	// Not a document at all: the caller gets no stderr copy rather than a panic.
	assert.False(t, hasWarnings([]byte("Workspace: not json")))
	assert.False(t, hasWarnings(nil))
}

// A load the renderer already recorded must not be printed twice: the document
// is on stdout, and the error is silenced so the top level does not repeat the
// same failure on stderr. Untested until now, and the silencing is what makes a
// write failure on the document invisible, so it is worth pinning.
func TestApplyJSONSilencesALoadFailureTheDocumentHolds(t *testing.T) {
	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)

	location := t.TempDir()
	// Malformed YAML: the loader renders it as a diagnostic, so Load fails with
	// project.ErrReported rather than a bare error.
	require.NoError(t, os.WriteFile(filepath.Join(location, "properties.yaml"), []byte(
		"version: rudder/v1\nkind: properties\nmetadata:\n  name: p\nspec:\n  properties: [\n"), 0o600))

	cmd := NewCmdApply()
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	cmd.SetOut(stdout)
	cmd.SetErr(stderr)

	err := telemetrytest.Execute(cmd, nil, []string{"--location", location, "--json", "--dry-run"})
	require.Error(t, err)

	var silent *cmderrors.SilentError
	require.ErrorAs(t, err, &silent, "the document holds the failure, so stderr must not repeat it")

	// The same error carries both marks, and this is the only place a real load
	// failure is checked for either. project.ErrReported silences it, above;
	// project.ErrValidationFailed is what turns it into exit code 2. Collapse the
	// two in project.go to one and one of these assertions fails.
	assert.Equal(t, cmderrors.ExitValidation, cmderrors.ExitCode(err))

	var doc struct {
		Diagnostics []struct {
			RuleID   string `json:"ruleId"`
			Severity string `json:"severity"`
		} `json:"diagnostics"`
		Summary struct {
			Errors int `json:"errors"`
		} `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(stdout.Bytes(), &doc),
		"a load failure puts validate's diagnostics document on stdout, got:\n%s", stdout)
	require.NotEmpty(t, doc.Diagnostics, "the document must name the failure it silenced")
	assert.Positive(t, doc.Summary.Errors)
	assert.Equal(t, "error", doc.Diagnostics[0].Severity)
}
