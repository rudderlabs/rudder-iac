package retl_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/rudderlabs/rudder-iac/api/client"
	retl "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The API's status and the outcome a reader is shown invert for two of the
// four cases. This is the whole reason Outcome exists, so it is pinned by
// example rather than by restating the switch.
func TestSyncOutcome(t *testing.T) {
	t.Parallel()

	sync := func(status retl.SyncStatus, failed int) retl.Sync {
		return retl.Sync{
			Status:  status,
			Metrics: retl.SyncMetrics{Failed: retl.SyncRowMetrics{Total: failed}},
		}
	}

	tests := map[string]struct {
		sync      retl.Sync
		outcome   retl.SyncOutcome
		delivered bool
	}{
		"a run still going is syncing":                  {sync(retl.SyncRunning, 0), retl.OutcomeSyncing, false},
		"a clean run succeeded":                         {sync(retl.SyncSucceeded, 0), retl.OutcomeSucceeded, true},
		"an api success with failed rows is a failure":  {sync(retl.SyncSucceeded, 3), retl.OutcomeFailed, false},
		"an api failure is an aborted run":              {sync(retl.SyncFailed, 0), retl.OutcomeAborted, false},
		"an aborted run with failed rows is still that": {sync(retl.SyncFailed, 7), retl.OutcomeAborted, false},
		"an unknown status is reported as-is":           {sync("paused", 0), retl.SyncOutcome("paused"), false},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tc.outcome, tc.sync.Outcome())
			assert.Equal(t, tc.delivered, tc.sync.Delivered())
		})
	}
}

func TestSyncDuration(t *testing.T) {
	t.Parallel()

	start := time.Date(2026, 9, 20, 10, 0, 0, 0, time.UTC)
	now := start.Add(5 * time.Minute)

	t.Run("a finished run measures to its end", func(t *testing.T) {
		t.Parallel()

		s := retl.Sync{Status: retl.SyncSucceeded, StartedAt: start, FinishedAt: start.Add(90 * time.Second)}
		assert.Equal(t, 90*time.Second, s.Duration(now))
	})

	// finishedAt carries no meaning until the run ends, and upstream has sent a
	// zero time there in the past.
	t.Run("a running sync measures to now", func(t *testing.T) {
		t.Parallel()

		s := retl.Sync{Status: retl.SyncRunning, StartedAt: start}
		assert.Equal(t, 5*time.Minute, s.Duration(now))
	})

	t.Run("a finished time before the start is not believed", func(t *testing.T) {
		t.Parallel()

		s := retl.Sync{Status: retl.SyncSucceeded, StartedAt: start, FinishedAt: start.Add(-time.Hour)}
		assert.Equal(t, 5*time.Minute, s.Duration(now))
	})
}

func TestSyncRequestsEscapeIDs(t *testing.T) {
	t.Parallel()

	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			return assertCall(t, req, "GET", "https://api.rudderstack.com/v2/retl-connections/a%2Fb/syncs/%23x%3Fy", "")
		},
		ResponseStatus: 200,
		ResponseBody:   `{"id":"#x?y"}`,
	})
	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	_, err = retl.NewRudderRETLStore(c).GetSync(context.Background(), "a/b", "#x?y")
	require.NoError(t, err)
	httpClient.AssertNumberOfCalls()
}

func TestGetSyncRejectsAnotherRun(t *testing.T) {
	t.Parallel()

	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		ResponseStatus: 200,
		ResponseBody:   `{"id":"run-2"}`,
	})
	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	_, err = retl.NewRudderRETLStore(c).GetSync(context.Background(), "conn-1", "run-1")
	assert.ErrorIs(t, err, retl.ErrInvalidResponse)
}

func TestSyncRequests(t *testing.T) {
	t.Parallel()

	const base = "https://api.rudderstack.com/v2/retl-connections/conn-1"
	var (
		ctx   = context.Background()
		since = time.Date(2026, 9, 20, 10, 0, 0, 0, time.UTC)
	)

	tests := map[string]struct {
		method, url, body, response string
		call                        func(retl.RETLStore) error
	}{
		"start": {
			method: "POST", url: base + "/start", body: `{"syncType":"incremental"}`, response: `{"syncId":"run-1"}`,
			call: func(s retl.RETLStore) error {
				_, err := s.StartSync(ctx, "conn-1", retl.SyncTypeIncremental)
				return err
			},
		},
		"stop": {
			method: "POST", url: base + "/stop", body: `{}`,
			call: func(s retl.RETLStore) error { return s.StopSync(ctx, "conn-1") },
		},
		"list": {
			method:   "GET",
			url:      base + "/syncs?page=2&per_page=5&started_after=2026-09-20T10%3A00%3A00Z&started_before=2026-09-20T11%3A00%3A00Z&status=failed",
			response: `{"syncs":[],"paging":{"total":0}}`,
			call: func(s retl.RETLStore) error {
				_, err := s.ListSyncs(ctx, "conn-1", retl.ListSyncsRequest{
					Page: 2, PerPage: 5, Status: retl.SyncFailed, StartedAfter: since, StartedBefore: since.Add(time.Hour),
				})
				return err
			},
		},
		"get": {
			method: "GET", url: base + "/syncs/run-1", response: `{"id":"run-1"}`,
			call: func(s retl.RETLStore) error {
				_, err := s.GetSync(ctx, "conn-1", "run-1")
				return err
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
				Validate: func(req *http.Request) bool {
					return assertCall(t, req, tc.method, tc.url, tc.body)
				},
				ResponseStatus: 200,
				ResponseBody:   tc.response,
			})
			c, err := client.New("test-token", client.WithHTTPClient(httpClient))
			require.NoError(t, err)

			require.NoError(t, tc.call(retl.NewRudderRETLStore(c)))
			httpClient.AssertNumberOfCalls()
		})
	}
}

func TestGetSyncRejectsAnEmptyRun(t *testing.T) {
	t.Parallel()

	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{ResponseStatus: 200, ResponseBody: `{}`})
	c, err := client.New("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)

	_, err = retl.NewRudderRETLStore(c).GetSync(context.Background(), "conn-1", "run-1")
	assert.ErrorIs(t, err, retl.ErrInvalidResponse)
}
