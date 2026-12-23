package retlconnection

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/api/client"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry/telemetrytest"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
)

const (
	listPath  = "/v2/retl-connections"
	startPath = "/v2/retl-connections/conn-1/start"
	stopPath  = "/v2/retl-connections/conn-1/stop"
	runPath   = "/v2/retl-connections/conn-1/syncs/run-1"

	listBody  = `{"data":[{"id":"conn-1","externalId":"crm"}],"paging":{"total":1}}`
	startBody = `{"syncId":"run-1"}`
	cleanRun  = `{"id":"run-1","status":"succeeded","startedAt":"2026-09-20T10:00:00Z","finishedAt":"2026-09-20T10:00:30Z","metrics":{"total":5,"succeeded":{"total":5},"failed":{"total":0},"changed":{"total":5}}}`
	lossyRun  = `{"id":"run-1","status":"succeeded","startedAt":"2026-09-20T10:00:00Z","finishedAt":"2026-09-20T10:00:30Z","metrics":{"total":5,"succeeded":{"total":2},"failed":{"total":3},"changed":{"total":5}}}`
)

type reply struct {
	status int
	body   string
}

type fakeAPI struct {
	mu       sync.Mutex
	replies  map[string][]reply
	requests []string
	bodies   []string
	tracked  *[]telemetrytest.Call
}

// useAPI serves each path's replies in order, repeating the last one.
// testutils.UseFakeAPIWith cannot answer with a status or record the query.
func useAPI(t *testing.T, replies map[string][]reply) *fakeAPI {
	t.Helper()

	testutils.UseFakeAPI(t)
	tracked := telemetrytest.Record(t)

	previous := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = previous })

	api := &fakeAPI{replies: replies, tracked: tracked}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		api.mu.Lock()
		defer api.mu.Unlock()

		body, _ := io.ReadAll(r.Body)
		api.requests = append(api.requests, r.Method+" "+r.URL.String())
		api.bodies = append(api.bodies, string(body))
		queue := api.replies[r.URL.Path]
		if len(queue) == 0 {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if len(queue) > 1 {
			api.replies[r.URL.Path] = queue[1:]
		}
		w.WriteHeader(queue[0].status)
		_, _ = io.WriteString(w, queue[0].body)
	}))
	t.Cleanup(srv.Close)
	testutils.SetConfig(t, "apiURL", srv.URL)

	return api
}

func (f *fakeAPI) seen() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.requests...)
}

func execute(cmd *cobra.Command, args ...string) (stdout, stderr string, err error) {
	var out, errOut bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(&errOut)
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	err = cmd.Execute()
	return out.String(), errOut.String(), err
}

func ok(body string) []reply { return []reply{{http.StatusOK, body}} }

func TestSyncRejectsBadArguments(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		want string
	}{
		"blank external id": {[]string{"  "}, "external ID cannot be empty"},
		"unknown type":      {[]string{"crm", "--type", "partial"}, `invalid --type "partial": must be full or incremental`},
		"zero timeout":      {[]string{"crm", "--timeout", "0"}, "--timeout must be greater than zero"},
		"negative timeout":  {[]string{"crm", "--timeout=-1s"}, "--timeout must be greater than zero"},
	} {
		t.Run(name, func(t *testing.T) {
			api := useAPI(t, nil)

			_, _, err := execute(newCmdSync(), tc.args...)
			assert.EqualError(t, err, tc.want)
			assert.Empty(t, api.seen())
		})
	}
}

func TestSyncUnknownExternalID(t *testing.T) {
	api := useAPI(t, map[string][]reply{listPath: ok(listBody)})

	_, _, err := execute(newCmdSync(), "nope")
	assert.EqualError(t, err, `no rETL connection with external id "nope" in this workspace`)
	require.Len(t, api.seen(), 1)
	assert.Contains(t, api.seen()[0], "hasExternalId=true")
}

func TestSyncWithFailedRowsExitsNonZero(t *testing.T) {
	useAPI(t, map[string][]reply{listPath: ok(listBody), startPath: ok(startBody), runPath: ok(lossyRun)})

	stdout, stderr, err := execute(newCmdSync(), "crm")
	assert.EqualError(t, err, "sync run-1 failed: 3 rows failed")
	assert.Contains(t, stdout, "3 failed")
	assert.Contains(t, stderr, "sync run-1 started")
}

// The 500 first stands for a run that has not reached the history yet.
func TestSyncJSONOutput(t *testing.T) {
	useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath:   {{http.StatusInternalServerError, `{"error":"Internal Server Error"}`}, {http.StatusOK, cleanRun}},
	})

	stdout, _, err := execute(newCmdSync(), "crm", "--json")
	require.NoError(t, err)
	assert.JSONEq(t, cleanRun, stdout)
}

func TestSyncReportsStatusWhileWaiting(t *testing.T) {
	running := `{"id":"run-1","status":"running","startedAt":"2026-09-20T10:00:00Z"}`
	useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath:   {{http.StatusOK, running}, {http.StatusOK, cleanRun}},
	})
	previous := statusInterval
	statusInterval = 0
	t.Cleanup(func() { statusInterval = previous })

	stdout, stderr, err := execute(newCmdSync(), "crm", "--json")
	require.NoError(t, err)
	assert.JSONEq(t, cleanRun, stdout)
	assert.Contains(t, stderr, "sync run-1: running, 0s elapsed\n")
}

func TestSyncTelemetry(t *testing.T) {
	for name, tc := range map[string]struct {
		args    []string
		run     string
		errored bool
		kind    string
	}{
		"a rejected type is not sent as typed": {[]string{"crm", "--type", "partial"}, cleanRun, true, "unknown"},
		"a failed run is errored":              {[]string{"crm", "--type", "full"}, lossyRun, true, "full"},
		"a clean run":                          {[]string{"crm"}, cleanRun, false, ""},
	} {
		t.Run(name, func(t *testing.T) {
			api := useAPI(t, map[string][]reply{listPath: ok(listBody), startPath: ok(startBody), runPath: ok(tc.run)})

			_, _, err := execute(newCmdSync(), tc.args...)
			assert.Equal(t, tc.errored, err != nil)
			assert.Equal(t, []telemetrytest.Call{{
				Command: "sync",
				Errored: tc.errored,
				Extras:  []telemetry.KV{{K: "type", V: tc.kind}, {K: "json", V: false}},
			}}, *api.tracked)
		})
	}
}

// A status request that never answers must not use up the whole wait.
func TestSyncGivesEachStatusRequestItsOwnLimit(t *testing.T) {
	previous := requestTimeout
	requestTimeout = 5 * time.Millisecond
	t.Cleanup(func() { requestTimeout = previous })

	store := &hangingStore{}
	_, err := awaitSync(context.Background(), store, "conn-1", "run-1", time.Minute, io.Discard)
	require.NoError(t, err)
	assert.Equal(t, 2, store.reads)
}

func TestSyncTimeoutSaysWhatIsKnown(t *testing.T) {
	previous := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = previous })

	for name, tc := range map[string]struct {
		store retlClient.RETLStore
		want  string
	}{
		"the run answered running": {runningStore{}, "it is still running"},
		"no read succeeded":        {&hangingStore{always: true}, "it may still be running"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := awaitSync(context.Background(), tc.store, "conn-1", "run-1", 20*time.Millisecond, io.Discard)
			assert.ErrorContains(t, err, tc.want)
		})
	}
}

func TestSyncStatusLineShowsTheLastError(t *testing.T) {
	useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath: {
			{http.StatusOK, `{"id":"run-1","status":"running","startedAt":"2026-09-20T10:00:00Z"}`},
			{http.StatusBadGateway, `{"error":"gateway down"}`},
			{http.StatusOK, cleanRun},
		},
	})
	previous := statusInterval
	statusInterval = 0
	t.Cleanup(func() { statusInterval = previous })

	_, stderr, err := execute(newCmdSync(), "crm")
	require.NoError(t, err)
	assert.Regexp(t, `sync run-1: running, 0s elapsed \(last check failed: .*gateway down.*\)`, stderr)
}

// hangingStore does not answer until its request is cancelled, on the first
// read or on every one.
type hangingStore struct {
	retlClient.RETLStore
	always bool
	reads  int
}

func (s *hangingStore) GetSync(ctx context.Context, _, _ string) (*retlClient.Sync, error) {
	s.reads++
	if s.always || s.reads == 1 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return &retlClient.Sync{ID: "run-1", Status: retlClient.SyncSucceeded}, nil
}

func TestSyncStopsWaitingOnClientError(t *testing.T) {
	api := useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath:   {{http.StatusUnauthorized, `{"error":"invalid token"}`}},
	})

	_, _, err := execute(newCmdSync(), "crm")
	assert.ErrorContains(t, err, "waiting for sync run-1")
	assert.ErrorContains(t, err, "invalid token")
	assert.Len(t, api.seen(), 3, "list, start and a single status read")
}

func TestSyncTimeoutReportsLastError(t *testing.T) {
	useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath:   {{http.StatusInternalServerError, `{"error":"run service down"}`}},
	})

	_, _, err := execute(newCmdSync(), "crm", "--timeout", "100ms")
	assert.ErrorContains(t, err, "did not finish within 100ms")
	assert.ErrorContains(t, err, "run service down")
}

func TestSyncWithoutWaiting(t *testing.T) {
	for name, tc := range map[string]struct {
		args []string
		body string
	}{
		"the API picks the type": {[]string{"crm", "--wait=false"}, `{}`},
		"the type is sent":       {[]string{"crm", "--wait=false", "--type", "full"}, `{"syncType":"full"}`},
	} {
		t.Run(name, func(t *testing.T) {
			api := useAPI(t, map[string][]reply{listPath: ok(listBody), startPath: ok(startBody)})

			stdout, _, err := execute(newCmdSync(), tc.args...)
			require.NoError(t, err)
			assert.Equal(t, "sync run-1 started\n", stdout)
			require.Len(t, api.seen(), 2, "list and start, no status read")
			assert.JSONEq(t, tc.body, api.bodies[1])
		})
	}
}

func TestSyncAbortedRunReturnsItsReason(t *testing.T) {
	useAPI(t, map[string][]reply{
		listPath:  ok(listBody),
		startPath: ok(startBody),
		runPath:   ok(`{"id":"run-1","status":"failed","error":"warehouse refused the login","startedAt":"2026-09-20T10:00:00Z","finishedAt":"2026-09-20T10:00:30Z"}`),
	})

	stdout, _, err := execute(newCmdSync(), "crm")
	assert.EqualError(t, err, "sync run-1 aborted: warehouse refused the login")
	assert.Contains(t, stdout, "warehouse refused the login")
}

func TestSyncStopsAtOnceOnUnusableResponse(t *testing.T) {
	for name, tc := range map[string]struct {
		start, run string
		requests   int
	}{
		"status does not parse": {startBody, `<html>`, 3},
		"start has no run ID":   {`{}`, cleanRun, 2},
	} {
		t.Run(name, func(t *testing.T) {
			api := useAPI(t, map[string][]reply{listPath: ok(listBody), startPath: ok(tc.start), runPath: ok(tc.run)})

			_, _, err := execute(newCmdSync(), "crm")
			assert.ErrorIs(t, err, retlClient.ErrInvalidResponse)
			assert.Len(t, api.seen(), tc.requests)
		})
	}
}

func TestStop(t *testing.T) {
	api := useAPI(t, map[string][]reply{listPath: ok(listBody), stopPath: {{http.StatusNoContent, ""}}})

	stdout, _, err := execute(newCmdStop(), "crm")
	require.NoError(t, err)
	assert.Equal(t, "stop requested for crm\n", stdout)
	require.Len(t, api.seen(), 2)
	assert.Equal(t, "POST "+stopPath, api.seen()[1])
}

// failingStore fails the first status read and succeeds after it.
type failingStore struct {
	retlClient.RETLStore
	status int
	reads  int
}

func (s *failingStore) GetSync(context.Context, string, string) (*retlClient.Sync, error) {
	s.reads++
	if s.reads == 1 {
		return nil, &client.APIError{HTTPStatusCode: s.status}
	}
	return &retlClient.Sync{ID: "run-1", Status: retlClient.SyncSucceeded}, nil
}

func TestAwaitSyncRetries(t *testing.T) {
	previous := pollInterval
	pollInterval = time.Millisecond
	t.Cleanup(func() { pollInterval = previous })

	for status, reads := range map[int]int{
		http.StatusBadRequest:          1,
		http.StatusUnauthorized:        1,
		http.StatusForbidden:           1,
		http.StatusNotFound:            2,
		http.StatusRequestTimeout:      2,
		http.StatusTooManyRequests:     2,
		http.StatusInternalServerError: 2,
		http.StatusBadGateway:          2,
	} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			store := &failingStore{status: status}

			_, err := awaitSync(context.Background(), store, "conn-1", "run-1", time.Minute, io.Discard)
			assert.Equal(t, reads, store.reads)
			assert.Equal(t, reads == 1, err != nil)
		})
	}
}

type runningStore struct{ retlClient.RETLStore }

func (runningStore) GetSync(context.Context, string, string) (*retlClient.Sync, error) {
	return &retlClient.Sync{Status: retlClient.SyncRunning}, nil
}

func TestAwaitSyncInterrupted(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := awaitSync(ctx, runningStore{}, "conn-1", "run-1", time.Minute, io.Discard)
	assert.ErrorIs(t, err, context.Canceled)
	assert.ErrorContains(t, err, "keeps running remotely")
}
