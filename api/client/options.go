package client

import (
	"fmt"
	"net/url"
)

type Option func(*Client) error

func WithBaseURL(baseURL string) Option {
	return func(c *Client) error {
		if baseURL == "" {
			return fmt.Errorf("%w: it is empty", ErrInvalidBaseURL)
		}
		// Caught here, a typo reports as the configuration mistake it is. Left to
		// the request, it comes back as a transport failure, which reads as "the
		// API is unreachable" when nothing was ever sent: "localhost:8080" parses
		// with scheme "localhost" and no host, and "http://bad host" does not
		// parse at all.
		parsed, err := url.Parse(baseURL)
		if err != nil {
			return fmt.Errorf("%w: %s", ErrInvalidBaseURL, err)
		}
		if parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return fmt.Errorf("%w: %q needs an http or https scheme and a host", ErrInvalidBaseURL, baseURL)
		}
		c.baseURL = baseURL
		return nil
	}
}

// WithRegionDiscovery resolves the workspace before the first API request when
// the configured URL is the default US control plane.
func WithRegionDiscovery() Option {
	return func(c *Client) error {
		c.discoverRegion = true
		return nil
	}
}

func WithHTTPClient(httpClient HTTPClient) Option {
	return func(c *Client) error {
		if httpClient == nil {
			return ErrInvalidHTTPClient
		}
		c.httpClient = httpClient
		return nil
	}
}

func WithUserAgent(userAgent string) Option {
	return func(c *Client) error {
		c.userAgent = userAgent
		return nil
	}
}

// SessionIDHeader carries the caller's telemetry session id. The API records it
// next to the user and workspace the token belongs to, so the caller's own
// usage events can be joined to them without the caller sending who it is.
const SessionIDHeader = "X-Rudder-Client-Session-Id"

// WithSessionID sends id in SessionIDHeader on every request. An empty id sends
// no header, which is what a caller with telemetry turned off passes.
func WithSessionID(id string) Option {
	return func(c *Client) error {
		c.sessionID = id
		return nil
	}
}
