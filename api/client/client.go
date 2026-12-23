package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

var ErrResourceNotFound = fmt.Errorf("resource not found")

// ErrIncompleteResponse marks a success response the API began and did not
// finish. The request is in the same position as one that never got a response
// at all, so callers that pick an exit code treat it the same way. An error
// status whose body breaks off comes back as an APIError instead, because there
// the status is the more specific signal.
var ErrIncompleteResponse = errors.New("reading response body")

type HTTPClient interface {
	Do(*http.Request) (*http.Response, error)
}

type Client struct {
	baseURL             string
	urlMu               sync.RWMutex
	regionMu            sync.Mutex
	discoverRegion      bool
	discoveredWorkspace *Workspace
	accessToken         string
	userAgent           string
	sessionID           string
	httpClient          HTTPClient

	Sources      *sources
	Destinations *destinations
	Connections  *connections
	Accounts     *accounts
	Workspaces   *workspaces
}

const (
	BASE_URL    = "https://api.rudderstack.com"
	BASE_URL_EU = "https://api.eu.rudderstack.com"
)

var (
	ErrEmptyAccessToken  = fmt.Errorf("access token cannot be empty")
	ErrInvalidBaseURL    = fmt.Errorf("invalid base url")
	ErrInvalidHTTPClient = fmt.Errorf("http client cannot be nil")
)

func New(accessToken string, options ...Option) (*Client, error) {
	client := &Client{
		baseURL:     BASE_URL,
		httpClient:  &http.Client{},
		accessToken: accessToken,
		userAgent:   "rudder-api-go/1.0.0",
	}

	client.Sources = &sources{service: client.service("/v2/sources")}
	client.Destinations = &destinations{service: client.service("/v2/destinations")}
	client.Connections = &connections{service: client.service("/v2/connections")}
	client.Accounts = &accounts{service: client.service("/v2/accounts")}
	client.Workspaces = &workspaces{client: client}

	for _, o := range options {
		if err := o(client); err != nil {
			return nil, err
		}
	}
	if client.discoverRegion {
		client.discoverRegion = isDefaultBaseURL(client.baseURL)
		if client.discoverRegion {
			client.baseURL = BASE_URL
		}
	}

	if client.accessToken == "" {
		return nil, ErrEmptyAccessToken
	}

	return client, nil
}

func (c *Client) URL(path string) string {
	c.urlMu.RLock()
	defer c.urlMu.RUnlock()
	if len(path) == 0 {
		return c.baseURL
	}

	return fmt.Sprintf("%s/%s", c.baseURL, strings.TrimPrefix(path, "/"))
}

func (c *Client) Do(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	if c.discoverRegion {
		if err := c.ensureRegion(ctx); err != nil {
			return nil, fmt.Errorf("fetching workspace information: %w", err)
		}
	}
	return c.do(ctx, method, path, body)
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader) ([]byte, error) {
	res, err := c.doRequest(ctx, method, path, body)
	if err != nil {
		return nil, err
	}

	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		// A body that breaks off loses what the API was saying, but not the status
		// it said it with, and on an error status that status is the signal a
		// complete body would have been classified on anyway: a 401 whose body
		// broke off is still an auth failure. Same reasoning as the unparseable
		// body below.
		if res.StatusCode < 200 || res.StatusCode > 299 {
			return nil, &APIError{
				HTTPStatusCode: res.StatusCode,
				Message:        fmt.Sprintf("could not read error response from API: %s", err),
			}
		}
		return nil, fmt.Errorf("%w: %w", ErrIncompleteResponse, err)
	}

	// check if response has an error status code and parse API error accordingly
	if res.StatusCode < 200 || res.StatusCode > 299 {
		apiError := &APIError{HTTPStatusCode: res.StatusCode}
		if len(data) > 0 {
			if err := json.Unmarshal(data, apiError); err != nil {
				// Return the APIError anyway: the status is what callers classify on,
				// and an unparseable body is exactly the case where it is all we have.
				// A gateway or proxy answers 401 and 502 with an HTML page, and
				// dropping the error here sent those back as unclassified.
				apiError.Message = fmt.Sprintf("could not parse error response from API: %s", err)
				return nil, apiError
			}
		}

		return nil, apiError
	}

	return data, nil
}

// Discovery runs on demand so local-only commands can construct providers
// without requiring the workspace endpoint.
func (c *Client) ensureRegion(ctx context.Context) error {
	c.regionMu.Lock()
	defer c.regionMu.Unlock()
	if c.discoveredWorkspace != nil {
		return nil
	}

	workspace, err := c.Workspaces.getByAuthToken(ctx)
	if err != nil {
		return err
	}
	if strings.EqualFold(strings.TrimSpace(workspace.Region), "EU") {
		c.urlMu.Lock()
		c.baseURL = BASE_URL_EU
		c.urlMu.Unlock()
	}
	c.discoveredWorkspace = workspace
	return nil
}

// isDefaultBaseURL accepts harmless spellings of the US endpoint while leaving
// custom gateways and URL paths under explicit caller control.
func isDefaultBaseURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || !strings.EqualFold(u.Scheme, "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return false
	}
	return strings.EqualFold(u.Hostname(), "api.rudderstack.com") && (u.Port() == "" || u.Port() == "443")
}

const (
	// Concurrent writers share one limit window and slots are not handed out fairly, so a call can lose rounds for
	// as long as the apply runs; any per-call bound on real waits would cap a whole apply at that bound. Real waits
	// are therefore bounded only by the context (Ctrl-C, a caller's deadline). This cap only stops a server that
	// keeps answering with a near-zero wait from spinning a call forever.
	maxImmediateRetries = 100
	immediateRetryWait  = time.Second
	maxRateLimitWait    = 2 * time.Minute
	baseRateLimitWait   = 2 * time.Second
)

// doRequest retries rate-limited responses for every method, as the server rejected them before acting on them.
func (c *Client) doRequest(ctx context.Context, method, path string, body io.Reader) (*http.Response, error) {
	var payload []byte
	if body != nil {
		var err error
		payload, err = io.ReadAll(body)
		// buffering detaches the body from the request, so the transport no longer closes it
		if closer, ok := body.(io.Closer); ok {
			_ = closer.Close()
		}
		if err != nil {
			return nil, fmt.Errorf("reading request body: %w", err)
		}
	}

	immediate := 0
	for retry := 0; ; retry++ {
		res, err := c.send(ctx, method, path, payload)
		if err != nil || res.StatusCode != http.StatusTooManyRequests {
			return res, err
		}

		base := retryAfterDelay(res.Header.Get("Retry-After"), retry)
		if base < immediateRetryWait {
			if immediate == maxImmediateRetries {
				return res, nil
			}
			immediate++
		}
		// a wait the context cannot outlast would only end in a deadline error, so surface the 429 instead
		deadline, hasDeadline := ctx.Deadline()
		if hasDeadline && time.Until(deadline) < base {
			return res, nil
		}
		// up to 10% jitter so concurrent callers told the same wait do not all retry at once; zero stays zero
		wait := base + rand.N(base/10+1) //nolint:gosec // timing jitter, not a secret
		// jitter must not turn a wait that fits before the deadline into one that does not
		if hasDeadline && time.Until(deadline) < wait {
			wait = base
		}

		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		if err := sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}

func (c *Client) send(ctx context.Context, method, path string, payload []byte) (*http.Response, error) {
	attempts := 1
	if isRetryableMethod(method) {
		attempts = 3
	}

	var err error
	for attempt := range attempts {
		req, reqErr := http.NewRequestWithContext(ctx, method, c.URL(path), bytes.NewReader(payload))
		if reqErr != nil {
			return nil, reqErr
		}

		req.Header.Add("Content-Type", "application/json")
		req.Header.Add("User-Agent", c.userAgent)
		req.Header.Add("Authorization", fmt.Sprintf("Bearer %s", c.accessToken))
		if c.sessionID != "" {
			req.Header.Add(SessionIDHeader, c.sessionID)
		}

		var res *http.Response
		res, err = c.httpClient.Do(req)
		if err == nil {
			return res, nil
		}
		if attempt == attempts-1 || ctx.Err() != nil || !isRetryableTransportError(err) {
			return nil, err
		}

		if err := sleep(ctx, time.Duration(attempt+1)*100*time.Millisecond); err != nil {
			return nil, err
		}
	}

	return nil, err
}

// sleep is a variable so tests can skip real waits.
var sleep = func(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

// retryAfterDelay reads a delta-seconds Retry-After, capped so a bad value cannot stall a run.
// Without a usable value it backs off exponentially by retry.
func retryAfterDelay(value string, retry int) time.Duration {
	if secs, err := strconv.Atoi(value); err == nil && secs >= 0 {
		return time.Duration(min(secs, int(maxRateLimitWait/time.Second))) * time.Second
	}
	// the shift is clamped because a large retry count would overflow the duration
	return min(baseRateLimitWait<<min(retry, 6), maxRateLimitWait)
}

func isRetryableMethod(method string) bool {
	switch strings.ToUpper(method) {
	case http.MethodGet, http.MethodHead, http.MethodOptions:
		return true
	default:
		return false
	}
}

func isRetryableTransportError(err error) bool {
	if err == nil {
		return false
	}

	var netErr net.Error
	if errors.As(err, &netErr) && (netErr.Timeout() || netErr.Temporary()) {
		return true
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection reset by peer") ||
		strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "unexpected eof")
}

func (c *Client) service(basePath string) *service {
	return &service{client: c, basePath: basePath}
}
