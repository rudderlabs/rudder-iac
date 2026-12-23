package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"

	"github.com/spf13/cobra"

	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFindByExternalID(t *testing.T) {
	t.Parallel()

	rows := map[string][]resources.ResourceData{
		"retl-source-sql-model": {
			{"id": "src-1", "externalId": "vip-customers", "name": "High Value Customers"},
			{"id": "src-2", "externalId": "orders", "name": "Orders"},
		},
	}

	t.Run("returns the single matching row", func(t *testing.T) {
		t.Parallel()

		f := &fakeLister{rows: rows}

		got, err := findByExternalID(context.Background(), f, "retl-source-sql-model", "orders", "rETL source")

		require.NoError(t, err)
		assert.Equal(t, lister.Filters{"hasExternalId": "true"}, f.filters)
		assert.Equal(t, []resources.ResourceData{{"id": "src-2", "externalId": "orders", "name": "Orders"}}, got)
	})

	// The external id is what an author wrote in a spec, so the message names
	// it rather than reporting an empty result.
	t.Run("names the missing id and the kind", func(t *testing.T) {
		t.Parallel()

		_, err := findByExternalID(context.Background(), &fakeLister{rows: rows}, "retl-source-sql-model", "nope", "rETL source")

		assert.EqualError(t, err, `no rETL source with external id "nope" in this workspace`)
	})

	t.Run("a listing failure is surfaced, not reported as missing", func(t *testing.T) {
		t.Parallel()

		_, err := findByExternalID(context.Background(), &fakeLister{err: errors.New("forbidden")}, "retl-source-sql-model", "orders", "rETL source")

		assert.EqualError(t, err, "forbidden")
	})

	// A resource whose listing carries no externalId can never be addressed;
	// this was true of sources and accounts until their List started emitting
	// it, and the failure looked like the resource not existing.
	t.Run("rows without an externalId never match", func(t *testing.T) {
		t.Parallel()

		_, err := findByExternalID(context.Background(),
			&fakeLister{rows: map[string][]resources.ResourceData{"account": {{"id": "acc-1", "name": "warehouse"}}}},
			"account", "warehouse", "account")

		assert.ErrorContains(t, err, `no account with external id "warehouse"`)
	})
}

func TestFindByExternalIDRefusesAnEmptyID(t *testing.T) {
	t.Parallel()

	f := &fakeLister{rows: map[string][]resources.ResourceData{
		"account": {{"id": "acc-1", "externalId": ""}},
	}}

	_, err := findByExternalID(context.Background(), f, "account", "", "account")

	assert.EqualError(t, err, "external id of the account must not be empty")
}

func TestFindByExternalIDRefusesAnAmbiguousID(t *testing.T) {
	t.Parallel()

	f := &fakeLister{rows: map[string][]resources.ResourceData{
		"retl-sources": {
			{"id": "src-1", "externalId": "users", "kind": "retl-source-sql-model"},
			{"id": "src-2", "externalId": "users", "kind": "retl-source-table"},
		},
	}}

	_, err := findByExternalID(context.Background(), f, "retl-sources", "users", "rETL source")

	assert.EqualError(t, err, `external id "users" matches more than one resource: retl-source-sql-model src-1, retl-source-table src-2`)
}

func TestViewFormat(t *testing.T) {
	t.Parallel()

	// The detailed form, not the table: the table is a bubbles TUI and fails
	// outright without a TTY, which a view read from a pipe must not do.
	assert.Equal(t, lister.DetailedFormat, viewFormat(false))
	assert.Equal(t, lister.JSONFormat, viewFormat(true))
}

func TestOneResourceIgnoresTheQuery(t *testing.T) {
	t.Parallel()

	row := resources.ResourceData{"id": "x"}
	got, err := oneResource{row}.List(context.Background(), "anything", lister.Filters{"a": "b"})

	require.NoError(t, err)
	assert.Equal(t, []resources.ResourceData{row}, got)
}

const (
	accountBody = `{"id":"acc-1","externalId":"analytics-pg","name":"Analytics PG","definition":{"name":"SOURCE_POSTGRES","type":"postgres","category":"source"},"options":{"host":"db.internal","password":"hunter2-secret"}}`
	// The second source is unmanaged and the third reads through another account.
	modelSourcesBody = `{"data":[` +
		`{"id":"src-1","externalId":"users","name":"Users","accountId":"acc-1","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"SELECT id -- key\nFROM users WHERE age > 18"}},` +
		`{"id":"src-2","name":"Scratch","accountId":"acc-1","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"select 1"}},` +
		`{"id":"src-3","externalId":"other","name":"Other","accountId":"acc-2","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"select 1"}}]}`
)

// useViewAPI serves the sources and one account that the API echoes a secret
// back for. A path left out of the answers fails. It returns the queries the
// fake API answered.
func useViewAPI(t *testing.T, without ...string) *[]string {
	t.Helper()

	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)
	bodies := map[string]string{
		"/v2/accounts?":          `{"data":[` + accountBody + `],"paging":{}}`,
		"/v2/accounts/acc-1?":    accountBody,
		"/v2/retl-sources?model": modelSourcesBody,
		"/v2/retl-sources?table": `{"data":[]}`,
	}
	for _, path := range without {
		delete(bodies, path)
	}
	return serveBySourceType(t, bodies)
}

// printed runs cmd and returns what it wrote, as text and as --json: the lister
// writes the first through ui and the second straight to stdout.
func printed(t *testing.T, newCmd func() *cobra.Command, args ...string) (string, string) {
	t.Helper()

	var text bytes.Buffer
	ui.SetWriter(&text)
	defer ui.RestoreWriter()
	require.NoError(t, telemetrytest.Execute(newCmd(), []string{"workspace"}, args))

	f, err := os.CreateTemp(t.TempDir(), "stdout")
	require.NoError(t, err)
	original := os.Stdout
	os.Stdout = f
	defer func() { os.Stdout = original }()
	require.NoError(t, telemetrytest.Execute(newCmd(), []string{"workspace"}, append(args, "--json")))

	out, err := os.ReadFile(f.Name())
	require.NoError(t, err)
	return text.String(), string(out)
}

func TestViewRetlSourcePrintsTheSQLThatRuns(t *testing.T) {
	queries := useViewAPI(t)

	text, jsonText := printed(t, NewCmdRetlSource, "view", "users")
	// The source listings are filtered; the account is read by ID, with no query.
	for _, q := range *queries {
		if q != "" {
			assert.Contains(t, q, "hasExternalId=true")
		}
	}

	assert.Contains(t, text, "SELECT id -- key\nFROM users WHERE age > 18")

	var got struct {
		Config struct {
			SQL string `json:"sql"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal([]byte(jsonText), &got))
	assert.Equal(t, "SELECT id -- key\nFROM users WHERE age > 18", got.Config.SQL)
}

func TestViewAccountMasksSecretsInOptions(t *testing.T) {
	useViewAPI(t)

	text, jsonText := printed(t, NewCmdAccounts, "view", "analytics-pg")

	for _, out := range []string{text, jsonText} {
		assert.Contains(t, out, "db.internal")
		assert.Contains(t, out, "(unknown)")
		assert.NotContains(t, out, "hunter2-secret")
	}
}

func TestViewRetlSourceNamesItsAccount(t *testing.T) {
	useViewAPI(t)

	text, jsonText := printed(t, NewCmdRetlSource, "view", "users")

	assert.Contains(t, text, "Analytics PG")
	assert.Contains(t, jsonText, `"account_id":"acc-1"`)
	assert.Contains(t, jsonText, `"accountName":"Analytics PG"`)
}

func TestViewRetlSourceStillPrintsWhenTheAccountLookupFails(t *testing.T) {
	useViewAPI(t, "/v2/accounts/acc-1?")

	var text, jsonText string
	stderr := captureStderr(t, func() {
		text, jsonText = printed(t, NewCmdRetlSource, "view", "users")
	})

	assert.Contains(t, text, "acc-1")
	assert.Contains(t, jsonText, `"account_id":"acc-1"`)
	assert.NotContains(t, jsonText, "accountName")
	assert.Contains(t, stderr, "could not get the source's account")
}

func TestViewAccountListsTheSourcesThatUseIt(t *testing.T) {
	useViewAPI(t)

	text, jsonText := printed(t, NewCmdAccounts, "view", "analytics-pg")

	assert.Contains(t, text, "externalId: users, kind: retl-source-sql-model, name: Users")
	var got struct {
		Sources []map[string]string `json:"sources"`
	}
	require.NoError(t, json.Unmarshal([]byte(jsonText), &got))
	assert.Equal(t, []map[string]string{
		{"name": "Users", "kind": "retl-source-sql-model", "externalId": "users"},
		{"name": "Scratch", "kind": "retl-source-sql-model"},
	}, got.Sources)
}

func TestViewAccountStillPrintsWhenTheSourceLookupFails(t *testing.T) {
	useViewAPI(t, "/v2/retl-sources?table")

	var text, jsonText string
	stderr := captureStderr(t, func() {
		text, jsonText = printed(t, NewCmdAccounts, "view", "analytics-pg")
	})

	assert.Contains(t, text, "Analytics PG")
	assert.NotContains(t, jsonText, `"sources"`)
	assert.Contains(t, stderr, "could not list the rETL sources that use this account")
}

// captureStderr swaps the process stderr, so its callers must not run in parallel.
func captureStderr(t *testing.T, run func()) string {
	t.Helper()

	f, err := os.CreateTemp(t.TempDir(), "stderr")
	require.NoError(t, err)
	original := os.Stderr
	os.Stderr = f
	defer func() { os.Stderr = original }()

	run()

	out, err := os.ReadFile(f.Name())
	require.NoError(t, err)
	return string(out)
}
