package retlconnection

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRenderSyncTable(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)
	start := now.Add(-2 * time.Hour)

	// Both rows come back from the API as "succeeded". Only one of them
	// delivered everything, and a history that showed them identically would
	// hide the run that dropped records.
	out := renderSyncTable([]retlClient.Sync{
		{
			ID: "run-clean", Status: retlClient.SyncSucceeded,
			StartedAt: start, FinishedAt: start.Add(30 * time.Second),
			Metrics: retlClient.SyncMetrics{Changed: retlClient.SyncRowMetrics{Total: 5}},
		},
		{
			ID: "run-lossy", Status: retlClient.SyncSucceeded,
			StartedAt: start, FinishedAt: start.Add(45 * time.Second),
			Metrics: retlClient.SyncMetrics{
				Changed: retlClient.SyncRowMetrics{Total: 9},
				Failed:  retlClient.SyncRowMetrics{Total: 4},
			},
		},
	}, now)

	assert.Contains(t, out, "RUN ID")
	assert.Contains(t, out, "run-clean")
	assert.Contains(t, out, "succeeded")
	assert.Contains(t, out, "run-lossy")
	assert.Contains(t, out, "failed", "an api success that dropped rows must not read as a success")
	assert.Contains(t, out, "2h ago")
}

func TestRelativeTime(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 9, 20, 12, 0, 0, 0, time.UTC)

	for _, tc := range []struct {
		name string
		at   time.Time
		want string
	}{
		{"seconds ago reads as just now", now.Add(-20 * time.Second), "just now"},
		{"minutes", now.Add(-5 * time.Minute), "5m ago"},
		{"hours", now.Add(-3 * time.Hour), "3h ago"},
		{"days", now.Add(-50 * time.Hour), "2d ago"},
		{"a zero time has no answer", time.Time{}, "-"},
		{"clock skew does not print a negative", now.Add(time.Minute), "just now"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.want, relativeTime(tc.at, now))
		})
	}
}

func TestSyncsCommandWiring(t *testing.T) {
	t.Parallel()

	var syncs *struct{ found bool }
	for _, c := range NewCmdRetlConnections().Commands() {
		if c.Name() == "syncs" {
			syncs = &struct{ found bool }{true}

			names := map[string]bool{}
			for _, sub := range c.Commands() {
				names[sub.Name()] = true
			}
			assert.True(t, names["list"])
			assert.True(t, names["view"])

			for _, sub := range c.Commands() {
				require.NotNil(t, sub.Flags().Lookup("json"), sub.Name()+" needs --json")
				if sub.Name() == "list" {
					require.NotNil(t, sub.Flags().Lookup("limit"))
					require.NotNil(t, sub.Flags().Lookup("status"))
					require.NotNil(t, sub.Flags().Lookup("since"))
					assert.Equal(t, "20", sub.Flags().Lookup("limit").DefValue)
				}
			}
		}
	}
	require.NotNil(t, syncs, "syncs must be registered under retl-connections")
}

const syncsPath = "/v2/retl-connections/conn-1/syncs"

const emptyHistory = `{"syncs":[],"paging":{"total":0}}`

func TestSyncsListSendsFilters(t *testing.T) {
	api := useAPI(t, map[string][]reply{listPath: ok(listBody), syncsPath: ok(emptyHistory)})

	before := time.Now().Add(-168 * time.Hour).Truncate(time.Second)
	stdout, _, err := execute(newCmdSyncsList(), "crm", "--limit", "5", "--page", "2", "--status", "failed", "--since", "168h")
	require.NoError(t, err)
	assert.Equal(t, "no runs match\n", stdout)

	require.Len(t, api.seen(), 2)
	sent, err := url.Parse(strings.TrimPrefix(api.seen()[1], "GET "))
	require.NoError(t, err)
	query := sent.Query()

	startedAfter, err := time.Parse(time.RFC3339, query.Get("started_after"))
	require.NoError(t, err)
	assert.WithinDuration(t, before, startedAfter, time.Minute)
	query.Del("started_after")
	assert.Equal(t, url.Values{"per_page": {"5"}, "page": {"2"}, "status": {"failed"}}, query)
}

func TestSyncsListNeverRun(t *testing.T) {
	useAPI(t, map[string][]reply{listPath: ok(listBody), syncsPath: ok(emptyHistory)})

	stdout, _, err := execute(newCmdSyncsList(), "crm")
	require.NoError(t, err)
	assert.Equal(t, "crm has no runs yet\n", stdout)
}

func TestSyncsListRejectsBadFlags(t *testing.T) {
	for name, tc := range map[string]struct {
		flag, value, want string
	}{
		"status":      {"--status", "aborted", `invalid --status "aborted": must be running, succeeded or failed`},
		"zero limit":  {"--limit", "0", "invalid --limit 0: must be between 1 and 100"},
		"large limit": {"--limit", "101", "invalid --limit 101: must be between 1 and 100"},
		"page":        {"--page", "0", "invalid --page 0: must be at least 1"},
		"since":       {"--since", "-1h", "invalid --since -1h0m0s: must not be negative"},
	} {
		t.Run(name, func(t *testing.T) {
			api := useAPI(t, nil)

			_, _, err := execute(newCmdSyncsList(), "crm", tc.flag, tc.value)
			assert.EqualError(t, err, tc.want)
			assert.Empty(t, api.seen())
		})
	}
}

func TestSyncsViewAfterServerError(t *testing.T) {
	for name, tc := range map[string]struct {
		history, want string
	}{
		"the whole history lacks the run": {
			emptyHistory,
			`no run "run-1" on rETL connection "crm"`,
		},
		"an older run may exist": {
			`{"syncs":[{"id":"run-2"}],"paging":{"total":101}}`,
			`run "run-1" is not among the latest 100 runs of rETL connection "crm"`,
		},
		"the run is there, so the server error stands": {
			`{"syncs":[{"id":"run-1"}],"paging":{"total":1}}`,
			"Internal Server Error",
		},
	} {
		t.Run(name, func(t *testing.T) {
			useAPI(t, map[string][]reply{
				listPath:  ok(listBody),
				runPath:   {{http.StatusInternalServerError, `{"error":"Internal Server Error"}`}},
				syncsPath: ok(tc.history),
			})

			_, _, err := execute(newCmdSyncsView(), "crm", "run-1")
			assert.ErrorContains(t, err, tc.want)
		})
	}
}
