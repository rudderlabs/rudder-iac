package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/spf13/cobra"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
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

	// The detailed form, not the table, which shows only a few of the fields.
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
		`{"id":"src-1","externalId":"users","name":"Users","accountId":"acc-1","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"SELECT id\n-- adults only\nFROM users WHERE age > 18"}},` +
		`{"id":"src-2","name":"Scratch","accountId":"acc-1","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"select 1"}},` +
		`{"id":"src-3","externalId":"other","name":"Other","accountId":"acc-2","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"select 1"}}]}`
)

const connectionBody = `{"id":"conn-1","externalId":"users-to-webhook","sourceId":"src-1","destinationId":"dst-1","enabled":true,` +
	`"schedule":{"type":"basic","everyMinutes":30},"syncBehaviour":"upsert","identifiers":[{"from":"id","to":"userId"}],` +
	`"mappings":[{"from":"email","to":"traits.email"}],"object":"Contact","cursorColumn":"updated_at",` +
	`"destinationConfig":{"apiToken":"hunter2-secret"}}`

// runBody finished with rows failed, which the API reports as "succeeded".
const runBody = `{"syncs":[{"id":"run-9","status":"succeeded","startedAt":"2026-12-20T10:00:00Z","finishedAt":"2026-12-20T10:05:00Z",` +
	`"error":"2 records rejected","metrics":{"total":1000002,"changed":{"total":1000002},"succeeded":{"total":1000000},"failed":{"total":2}}}],` +
	`"paging":{"total":7}}`

// useViewAPI serves the sources, one connection, and one account that the API
// echoes a secret back for. A path left out of the answers fails. It returns the queries the
// fake API answered.
func useViewAPI(t *testing.T, without ...string) *[]string {
	t.Helper()

	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)
	bodies := map[string]string{
		"/v2/accounts?":                      `{"data":[` + accountBody + `],"paging":{}}`,
		"/v2/accounts/acc-1?":                accountBody,
		"/v2/retl-sources?model":             modelSourcesBody,
		"/v2/retl-sources?table":             `{"data":[]}`,
		"/v2/retl-connections?":              `{"data":[` + connectionBody + `],"paging":{}}`,
		"/v2/retl-connections/conn-1?":       connectionBody,
		"/v2/retl-connections/conn-1/syncs?": runBody,
		"/v2/destinations?":                  `{"destinations":[{"id":"dst-1","name":"Webhook"}],"paging":{}}`,
		"/v2/retl-sources?":                  modelSourcesBody,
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

	out := testutils.CaptureStdout(t, func() {
		require.NoError(t, telemetrytest.Execute(newCmd(), []string{"workspace"}, append(args, "--json")))
	})
	return text.String(), out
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

	assert.Contains(t, text, "SELECT id\n-- adults only\nFROM users WHERE age > 18")

	var got struct {
		Config struct {
			SQL string `json:"sql"`
		} `json:"config"`
	}
	require.NoError(t, json.Unmarshal([]byte(jsonText), &got))
	assert.Equal(t, "SELECT id\n-- adults only\nFROM users WHERE age > 18", got.Config.SQL)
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
	stderr := testutils.CaptureStderr(t, func() {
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
	stderr := testutils.CaptureStderr(t, func() {
		text, jsonText = printed(t, NewCmdAccounts, "view", "analytics-pg")
	})

	assert.Contains(t, text, "Analytics PG")
	assert.NotContains(t, jsonText, `"sources"`)
	assert.Contains(t, stderr, "could not list the rETL sources that use this account")
}

func TestViewRetlConnectionShowsItsConfiguration(t *testing.T) {
	useViewAPI(t)

	text, jsonText := printed(t, NewCmdRetlConnections, "view", "users-to-webhook")

	for _, want := range []string{"from: email, to: traits.email", "everyMinutes:", "30", "Contact", "updated_at"} {
		assert.Contains(t, text, want)
	}
	assert.NotContains(t, text+jsonText, "hunter2-secret")

	var got struct {
		Schedule     map[string]any      `json:"schedule"`
		Mappings     []map[string]string `json:"mappings"`
		Object       string              `json:"object"`
		CursorColumn string              `json:"cursorColumn"`
	}
	require.NoError(t, json.Unmarshal([]byte(jsonText), &got))
	assert.Equal(t, map[string]any{"type": "basic", "everyMinutes": float64(30)}, got.Schedule)
	assert.Equal(t, []map[string]string{{"from": "email", "to": "traits.email"}}, got.Mappings)
	assert.Equal(t, "Contact", got.Object)
	assert.Equal(t, "updated_at", got.CursorColumn)
}

// The table's details pane prints every field of a row, so a long field on the
// list rows pushes the table off the screen.
func TestListRetlConnectionsLeavesOutTheViewFields(t *testing.T) {
	useViewAPI(t)

	_, jsonText := printed(t, NewCmdRetlConnections, "list")

	var row map[string]any
	require.NoError(t, json.Unmarshal([]byte(jsonText), &row))
	assert.ElementsMatch(t, []string{
		"id", "name", "externalId", "enabled", "sourceId", "sourceName", "destinationId", "destinationName", "skipped",
	}, slices.Collect(maps.Keys(row)))
}

// Folding lines moves code into a "--" comment, so it is done only for the list
// table's details pane, never where the SQL is read back.
func TestRetlSourceSQLIsFoldedOnlyForTheListTable(t *testing.T) {
	useViewAPI(t)

	const written = `"sql":"SELECT id\n-- adults only\nFROM users WHERE age \u003e 18"`

	_, listJSON := printed(t, NewCmdRetlSource, "list")
	assert.Contains(t, listJSON, written)
	viewText, viewJSON := printed(t, NewCmdRetlSource, "view", "users")
	assert.Contains(t, viewText, "SELECT id\n-- adults only\nFROM users WHERE age > 18")
	assert.Contains(t, viewJSON, written)

	// The static table prints no SQL, so the fold is checked where the rows are
	// made.
	f := &fakeLister{rows: map[string][]resources.ResourceData{
		"sql": {{"config": map[string]any{"sql": "SELECT id\n-- adults only\nFROM users"}}},
	}}
	rows, err := allKinds{provider: f, kinds: []string{"sql"}, oneLineSQL: true}.List(context.Background(), "", nil)
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"sql": "SELECT id -- adults only FROM users"}, rows[0]["config"])
}

func TestViewRetlConnectionShowsItsLastRun(t *testing.T) {
	queries := useViewAPI(t)

	text, jsonText := printed(t, NewCmdRetlConnections, "view", "users-to-webhook")

	assert.Contains(t, *queries, "per_page=1")
	for _, want := range []string{"run-9", "failed", "2026-12-20T10:00:00Z", "2026-12-20T10:05:00Z", "1000000", "2 records rejected"} {
		assert.Contains(t, text, want)
	}

	var got struct {
		LastRun map[string]any `json:"lastRun"`
	}
	require.NoError(t, json.Unmarshal([]byte(jsonText), &got))
	assert.Equal(t, map[string]any{
		"id":         "run-9",
		"outcome":    "failed",
		"startedAt":  "2026-12-20T10:00:00Z",
		"finishedAt": "2026-12-20T10:05:00Z",
		"rows":       map[string]any{"changed": float64(1000002), "delivered": float64(1000000), "failed": float64(2)},
		"error":      "2 records rejected",
	}, got.LastRun)
}

func TestViewRetlConnectionSaysItHasNoRuns(t *testing.T) {
	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)
	serveBySourceType(t, map[string]string{
		"/v2/retl-connections?":              `{"data":[` + connectionBody + `],"paging":{}}`,
		"/v2/retl-connections/conn-1?":       connectionBody,
		"/v2/retl-connections/conn-1/syncs?": `{"syncs":[],"paging":{"total":0}}`,
		"/v2/retl-sources?":                  modelSourcesBody,
		"/v2/destinations?":                  `{"destinations":[],"paging":{}}`,
	})

	text, jsonText := printed(t, NewCmdRetlConnections, "view", "users-to-webhook")

	assert.Contains(t, text, "no runs yet")
	assert.Contains(t, jsonText, `"lastRun":{"outcome":"no runs yet"}`)
}

func TestViewRetlConnectionStillPrintsWhenTheRunLookupFails(t *testing.T) {
	useViewAPI(t, "/v2/retl-connections/conn-1/syncs?")

	var text, jsonText string
	stderr := testutils.CaptureStderr(t, func() {
		text, jsonText = printed(t, NewCmdRetlConnections, "view", "users-to-webhook")
	})

	assert.Contains(t, text, "traits.email")
	assert.NotContains(t, jsonText, "lastRun")
	assert.Contains(t, stderr, "could not get the connection's last run")
}

func TestSourceListingFoldsSQLOnlyForTheTable(t *testing.T) {
	t.Parallel()

	p := &fakeLister{}

	sources, format := sourceListing(p, false)
	assert.Equal(t, allKinds{provider: p, kinds: sourceKinds, oneLineSQL: true}, sources)
	assert.Equal(t, lister.TableFormat, format)

	sources, format = sourceListing(p, true)
	assert.Equal(t, allKinds{provider: p, kinds: sourceKinds}, sources)
	assert.Equal(t, lister.JSONFormat, format)
}

func TestMaskOptions(t *testing.T) {
	row := func(definition string) resources.ResourceData {
		return resources.ResourceData{
			"definition": map[string]string{"name": definition},
			"options":    json.RawMessage(`{"accountNumber":9007199254740993,"token":"hunter2-secret","auth":{"password":"hunter2-secret"}}`),
		}
	}

	t.Run("an unregistered definition has every value masked", func(t *testing.T) {
		got := row("SOURCE_UNKNOWN")
		require.NoError(t, maskOptions(got))

		out, err := json.Marshal(got["options"])
		require.NoError(t, err)
		assert.NotContains(t, string(out), "hunter2-secret")
		assert.NotContains(t, string(out), "9007199254740993")
		assert.Contains(t, string(out), `"token"`)
	})

	t.Run("a large number keeps its precision", func(t *testing.T) {
		got := row("SOURCE_POSTGRES")
		require.NoError(t, maskOptions(got))

		out, err := json.Marshal(got["options"])
		require.NoError(t, err)
		assert.Contains(t, string(out), "9007199254740993")
	})
}

func TestAddConnectionDetailsPrintsUnsetListsAsEmpty(t *testing.T) {
	row := resources.ResourceData{}
	addConnectionDetails(row, &retlClient.RETLConnection{})

	out, err := json.Marshal(row)
	require.NoError(t, err)
	assert.Contains(t, string(out), `"identifiers":[]`)
	assert.Contains(t, string(out), `"mappings":[]`)
	assert.Contains(t, string(out), `"constants":[]`)
	assert.NotContains(t, string(out), `"event"`)
}

func TestMaskOptionsMasksEveryValueOfAnOAuthDefinition(t *testing.T) {
	definition := "DESTINATION_GOOGLE_ADWORDS_OFFLINE_CONVERSIONS_OAUTH"
	require.True(t, accounts.IsOAuthDefinition(definition))

	out, err := json.Marshal(accounts.MaskOptions(definition, map[string]any{"access_token": "hunter2-secret"}))
	require.NoError(t, err)
	assert.NotContains(t, string(out), "hunter2-secret")
}
