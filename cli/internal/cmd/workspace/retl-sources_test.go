package workspace

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/spf13/cobra"

	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/sqlmodel"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/table"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeLister serves canned rows per resource type and records what was asked
// for, so a fan-out can be checked without a provider or a network.
type fakeLister struct {
	rows map[string][]resources.ResourceData
	err  error
	// errFor fails one resource type only.
	errFor map[string]error
	asked  []string
	// filters is what the last call asked with.
	filters lister.Filters
}

func (f *fakeLister) List(_ context.Context, resourceType string, filters lister.Filters) ([]resources.ResourceData, error) {
	f.filters = filters
	f.asked = append(f.asked, resourceType)
	if f.err != nil {
		return nil, f.err
	}
	return f.rows[resourceType], f.errFor[resourceType]
}

func TestAllKindsList(t *testing.T) {
	t.Parallel()

	t.Run("tags every row with the kind it came from", func(t *testing.T) {
		t.Parallel()

		f := &fakeLister{rows: map[string][]resources.ResourceData{
			sqlmodel.ResourceType: {{"id": "src-1", "name": "Users"}},
			table.ResourceType:    {{"id": "src-2", "name": "Orders"}},
		}}

		got, err := allKinds{provider: f, kinds: []string{sqlmodel.ResourceType, table.ResourceType}}.
			List(context.Background(), "retl-sources", nil)

		require.NoError(t, err)
		assert.Equal(t, []resources.ResourceData{
			{"id": "src-1", "name": "Users", "kind": sqlmodel.ResourceType},
			{"id": "src-2", "name": "Orders", "kind": table.ResourceType},
		}, got)
		assert.Equal(t, []string{sqlmodel.ResourceType, table.ResourceType}, f.asked,
			"kinds are listed in the declared order, so the table is deterministic")
	})

	t.Run("a failure on a later kind fails the whole list", func(t *testing.T) {
		t.Parallel()

		f := &fakeLister{
			rows:   map[string][]resources.ResourceData{sqlmodel.ResourceType: {{"id": "src-1"}}},
			errFor: map[string]error{table.ResourceType: errors.New("boom")},
		}

		got, err := allKinds{provider: f, kinds: []string{sqlmodel.ResourceType, table.ResourceType}}.
			List(context.Background(), "retl-sources", nil)

		assert.EqualError(t, err, "listing retl-source-table: boom")
		assert.Nil(t, got)
	})
}

// serveBySourceType points the CLI at a fake API whose answers are keyed by path
// and sourceType, which the two source kinds differ only by. It returns the
// query of every request it answered.
func serveBySourceType(t *testing.T, bodies map[string]string) *[]string {
	t.Helper()

	var queries []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/v2/workspace" {
			fmt.Fprint(w, `{"workspace":{"id":"ws-fake"}}`)
			return
		}
		body, ok := bodies[r.URL.Path+"?"+r.URL.Query().Get("sourceType")]
		if !ok {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		queries = append(queries, r.URL.RawQuery)
		fmt.Fprint(w, body)
	}))
	t.Cleanup(srv.Close)
	testutils.SetConfig(t, "apiURL", srv.URL)
	return &queries
}

// Runs both list commands through RunE against a fake API, so a command wired to
// fewer source kinds than the workspace has fails here.
func TestRetlListCommandsCoverBothSourceKinds(t *testing.T) {
	testutils.UseFakeAPI(t)
	telemetrytest.Record(t)

	bodies := map[string]string{
		"/v2/retl-sources?model": `{"data":[{"id":"src-model","name":"Users","sourceType":"model","sourceDefinitionName":"postgres","config":{"primaryKey":"id","sql":"select 1"}}]}`,
		"/v2/retl-sources?table": `{"data":[{"id":"src-table","name":"Orders","sourceType":"table","sourceDefinitionName":"postgres","config":{"primaryKey":"id","schema":"public","table":"orders"}}]}`,
		"/v2/retl-sources?":      `{"data":[{"id":"src-model","name":"Users","sourceType":"model"},{"id":"src-table","name":"Orders","sourceType":"table"}]}`,
		"/v2/retl-connections?":  `{"data":[{"id":"conn-1","sourceId":"src-model","destinationId":"dst-1"},{"id":"conn-2","sourceId":"src-table","destinationId":"dst-1"}],"paging":{}}`,
		"/v2/destinations?":      `{"destinations":[{"id":"dst-1","name":"Webhook"}],"paging":{}}`,
	}
	serveBySourceType(t, bodies)

	run := func(cmd *cobra.Command) string {
		var out bytes.Buffer
		ui.SetWriter(&out)
		defer ui.RestoreWriter()

		require.NoError(t, telemetrytest.Execute(cmd, []string{"workspace"}, []string{"list"}))
		return out.String()
	}

	sources := run(NewCmdRetlSource())
	assert.Contains(t, sources, sqlmodel.ResourceType)
	assert.Contains(t, sources, table.ResourceType)

	connections := run(NewCmdRetlConnections())
	assert.Contains(t, connections, "Users -> Webhook")
	assert.Contains(t, connections, "Orders -> Webhook")
}
