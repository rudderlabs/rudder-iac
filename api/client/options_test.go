package client_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/api/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClientOptionBaseURL(t *testing.T) {
	c, err := client.New("some-access-token", client.WithBaseURL("https://some-base-url"))
	assert.NoError(t, err)
	assert.Equal(t, "https://some-base-url/path", c.URL("path"))
}

func TestClientOptionBaseURLEmpty(t *testing.T) {
	_, err := client.New("some-access-token", client.WithBaseURL(""))
	assert.ErrorIs(t, err, client.ErrInvalidBaseURL)
}

// Rejected at construction, a typo reports as the configuration mistake it is.
// Left to the request, every one of these came back as a transport failure, which
// tells the caller the API is unreachable when nothing was ever sent.
func TestClientOptionBaseURLNeedsASchemeAndAHost(t *testing.T) {
	for _, baseURL := range []string{
		"localhost:8080",
		"api.rudderstack.com",
		"http://bad host",
		"ftp://api.rudderstack.com",
		"https://",
	} {
		t.Run(baseURL, func(t *testing.T) {
			_, err := client.New("some-access-token", client.WithBaseURL(baseURL))
			assert.ErrorIs(t, err, client.ErrInvalidBaseURL)
		})
	}
}

func TestClientOptionHTTPClient(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			return testutils.ValidateRequest(t, req, "GET", "https://example.com/path", "")
		},
		ResponseStatus: 200,
		ResponseBody:   "test",
	})

	c, err := client.New("some-access-token",
		client.WithBaseURL("https://example.com"),
		client.WithHTTPClient(httpClient))
	require.Nil(t, err)

	res, err := c.Do(context.Background(), "GET", "path", nil)
	require.NoError(t, err)
	assert.Equal(t, "test", string(res))
	httpClient.AssertNumberOfCalls()
}

func TestClientOptionHTTPClientNil(t *testing.T) {
	_, err := client.New("some-access-token", client.WithHTTPClient(nil))
	assert.Equal(t, client.ErrInvalidHTTPClient, err)
}

func TestClientOptionWithUserAgent(t *testing.T) {
	httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
		Validate: func(req *http.Request) bool {
			return assert.Equal(t, "test-agent", req.UserAgent())
		},
		ResponseStatus: 200,
		ResponseBody:   "test",
	})

	c, err := client.New("some-access-token",
		client.WithBaseURL("https://example.com"),
		client.WithUserAgent("test-agent"),
		client.WithHTTPClient(httpClient))
	require.Nil(t, err)

	res, err := c.Do(context.Background(), "GET", "path", nil)
	require.NoError(t, err)
	assert.Equal(t, "test", string(res))
	httpClient.AssertNumberOfCalls()
}

func TestClientOptionWithSessionID(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		wantSet bool
	}{
		{name: "sends the session id", id: "5f0c4b8e-2a1d-4c3e-9f7a-6b5d4c3e2a1f", wantSet: true},
		{name: "an empty id sends no header", id: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			httpClient := testutils.NewMockHTTPClient(t, testutils.Call{
				Validate: func(req *http.Request) bool {
					values, set := req.Header[http.CanonicalHeaderKey(client.SessionIDHeader)]
					if !tt.wantSet {
						return assert.False(t, set)
					}
					return assert.Equal(t, []string{tt.id}, values)
				},
				ResponseStatus: 200,
				ResponseBody:   "test",
			})

			c, err := client.New("some-access-token",
				client.WithBaseURL("https://example.com"),
				client.WithSessionID(tt.id),
				client.WithHTTPClient(httpClient))
			require.NoError(t, err)

			_, err = c.Do(context.Background(), "GET", "path", nil)
			require.NoError(t, err)
			httpClient.AssertNumberOfCalls()
		})
	}
}
