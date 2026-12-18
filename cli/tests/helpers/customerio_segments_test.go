package helpers

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const stubAppValue = "app-key-for-tests"

// fakeCustomerio serves GET and POST /v1/segments from segments and records
// every segment a POST creates.
type fakeCustomerio struct {
	segments []customerioSegment
	created  []map[string]string
	status   int
}

func (f *fakeCustomerio) serve(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer "+stubAppValue, r.Header.Get("Authorization"))
		assert.Equal(t, "/v1/segments", r.URL.Path)
		if f.status != 0 {
			w.WriteHeader(f.status)
			return
		}
		switch r.Method {
		case http.MethodGet:
			_ = json.NewEncoder(w).Encode(map[string]any{"segments": f.segments})
		case http.MethodPost:
			var body struct {
				Segment map[string]string `json:"segment"`
			}
			assert.NoError(t, json.NewDecoder(r.Body).Decode(&body))
			f.created = append(f.created, body.Segment)
			_ = json.NewEncoder(w).Encode(map[string]any{"segment": map[string]any{"id": 900, "name": body.Segment["name"], "type": "manual"}})
		default:
			t.Errorf("unexpected method %s", r.Method)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func ensure(t *testing.T, f *fakeCustomerio) ([]int, error) {
	t.Helper()
	srv := f.serve(t)
	return CustomerioSegments{BaseURL: srv.URL, AppAPIKey: stubAppValue, Client: srv.Client()}.
		EnsureManual(context.Background(), []string{"audience A", "audience B"}, "rudder-cli e2e")
}

func TestEnsureManualSegments(t *testing.T) {
	t.Parallel()

	t.Run("uses the two existing manual segments with the lowest ids, whatever their names", func(t *testing.T) {
		t.Parallel()
		f := &fakeCustomerio{segments: []customerioSegment{
			{ID: 42, Name: "newsletter", Type: "manual"},
			{ID: 3, Name: "all users", Type: "dynamic"},
			{ID: 7, Name: "other", Type: "manual"},
			{ID: 19, Name: "vip", Type: "manual"},
		}}

		ids, err := ensure(t, f)
		require.NoError(t, err)
		assert.Equal(t, []int{7, 19}, ids)
		assert.Empty(t, f.created)
	})

	t.Run("creates only the shortfall", func(t *testing.T) {
		t.Parallel()
		f := &fakeCustomerio{segments: []customerioSegment{{ID: 42, Name: "newsletter", Type: "manual"}}}

		ids, err := ensure(t, f)
		require.NoError(t, err)
		assert.Equal(t, []int{42, 900}, ids)
		assert.Equal(t, []map[string]string{{"name": "audience A", "description": "rudder-cli e2e"}}, f.created)
	})

	t.Run("skips a name a non-manual segment holds, and fails when no name is left", func(t *testing.T) {
		t.Parallel()
		f := &fakeCustomerio{segments: []customerioSegment{{ID: 42, Name: "audience A", Type: "dynamic"}}}

		_, err := ensure(t, f)
		require.ErrorContains(t, err, "every name to create is taken")
		assert.Equal(t, []map[string]string{{"name": "audience B", "description": "rudder-cli e2e"}}, f.created)
	})

	t.Run("creates both in an empty workspace", func(t *testing.T) {
		t.Parallel()
		f := &fakeCustomerio{}

		ids, err := ensure(t, f)
		require.NoError(t, err)
		assert.Len(t, ids, 2)
		assert.Equal(t, []map[string]string{
			{"name": "audience A", "description": "rudder-cli e2e"},
			{"name": "audience B", "description": "rudder-cli e2e"},
		}, f.created)
	})

	t.Run("fails on a non-2xx answer without echoing the key", func(t *testing.T) {
		t.Parallel()
		f := &fakeCustomerio{status: http.StatusUnauthorized}

		_, err := ensure(t, f)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "401")
		assert.NotContains(t, err.Error(), stubAppValue)
	})
}

func TestCustomerioAppAPIBaseURL(t *testing.T) {
	t.Parallel()

	us, err := CustomerioAppAPIBaseURL("US")
	require.NoError(t, err)
	assert.Equal(t, "https://api.customer.io", us)
	eu, err := CustomerioAppAPIBaseURL("EU")
	require.NoError(t, err)
	assert.Equal(t, "https://api-eu.customer.io", eu)
	_, err = CustomerioAppAPIBaseURL("APAC")
	assert.Error(t, err)
}

// A stalled Customer.io call must fail the suite instead of holding the e2e
// lane until the go test timeout.
func TestCustomerioDefaultClientTimesOut(t *testing.T) {
	t.Parallel()

	assert.Equal(t, customerioRequestTimeout, customerioDefaultClient.Timeout)
	assert.Positive(t, customerioDefaultClient.Timeout)
}
