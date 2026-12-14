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
