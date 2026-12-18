package helpers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// customerioRequestTimeout bounds each Customer.io call when the caller sets
// no client, so a stalled call fails the suite instead of holding the e2e lane
// until the go test timeout.
const customerioRequestTimeout = 30 * time.Second

var customerioDefaultClient = &http.Client{Timeout: customerioRequestTimeout}

// customerioAppAPIBaseURLs are the Customer.io App API roots per data center,
// as rudder-integrations-info's CustomerIOSegment SDK uses them.
var customerioAppAPIBaseURLs = map[string]string{
	"US": "https://api.customer.io",
	"EU": "https://api-eu.customer.io",
}

// CustomerioAppAPIBaseURL returns the App API root for a Customer.io region.
func CustomerioAppAPIBaseURL(region string) (string, error) {
	base, ok := customerioAppAPIBaseURLs[region]
	if !ok {
		return "", fmt.Errorf("unknown Customer.io region %q: want US or EU", region)
	}
	return base, nil
}

// CustomerioSegments finds and creates manual segments through the
// Customer.io App API. Client is optional; without it each call times out
// after customerioRequestTimeout.
type CustomerioSegments struct {
	BaseURL   string
	AppAPIKey string
	Client    *http.Client
}

type customerioSegment struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Type string `json:"type"`
}

// EnsureManual returns the id of the manual segment with this exact name,
// creating it when there is none. A segment of the same name that is not
// manual is never reused: a Reverse ETL audience can only write to a manual
// segment. Segments are never deleted, so reruns reuse the same ones.
func (c CustomerioSegments) EnsureManual(ctx context.Context, name, description string) (int, error) {
	var listed struct {
		Segments []customerioSegment `json:"segments"`
	}
	if err := c.do(ctx, http.MethodGet, "/v1/segments", nil, &listed); err != nil {
		return 0, fmt.Errorf("listing segments: %w", err)
	}
	for _, segment := range listed.Segments {
		if segment.Name == name && segment.Type == "manual" {
			return segment.ID, nil
		}
	}

	body := map[string]any{"segment": map[string]string{"name": name, "description": description}}
	var created struct {
		Segment customerioSegment `json:"segment"`
	}
	if err := c.do(ctx, http.MethodPost, "/v1/segments", body, &created); err != nil {
		return 0, fmt.Errorf("creating segment %q: %w", name, err)
	}
	if created.Segment.ID <= 0 {
		return 0, fmt.Errorf("creating segment %q: response has no segment id", name)
	}
	return created.Segment.ID, nil
}

// do sends one request and decodes a 2xx response into out. An error names
// the method, path and status, and never the key.
func (c CustomerioSegments) do(ctx context.Context, method, path string, in, out any) error {
	var reader io.Reader
	if in != nil {
		payload, err := json.Marshal(in)
		if err != nil {
			return fmt.Errorf("encoding request: %w", err)
		}
		reader = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, reader)
	if err != nil {
		return fmt.Errorf("building request: %w", err)
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.AppAPIKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	client := c.Client
	if client == nil {
		client = customerioDefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		// The transport error carries the URL, not the header.
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s %s: Customer.io answered %s", method, path, resp.Status)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%s %s: decoding response: %w", method, path, err)
	}
	return nil
}
