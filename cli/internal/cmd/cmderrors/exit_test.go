package cmderrors

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"syscall"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/auth"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	dgvalidator "github.com/rudderlabs/rudder-iac/cli/internal/providers/datagraph/validator"
	"github.com/stretchr/testify/assert"
)

func TestExitCode(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		expected int
	}{
		{
			name:     "no error",
			err:      nil,
			expected: ExitOK,
		},
		{
			// The commands wrap before returning, so classification has to survive
			// an arbitrary depth of %w.
			name:     "validation failure wrapped by the command",
			err:      fmt.Errorf("validating project: %w", fmt.Errorf("%w: syntax validation failed", project.ErrValidationFailed)),
			expected: ExitValidation,
		},
		{
			name:     "expired or rejected credentials",
			err:      fmt.Errorf("fetching workspace: %w", &client.APIError{HTTPStatusCode: http.StatusUnauthorized}),
			expected: ExitAuth,
		},
		{
			name:     "token lacks permission for the resource",
			err:      &client.APIError{HTTPStatusCode: http.StatusForbidden, Message: "insufficient permission for this workspace"},
			expected: ExitAuth,
		},
		{
			// Not credentials: see APIError.PermissionDenied.
			name:     "403 refusing a business rule, not a permission problem",
			err:      &client.APIError{HTTPStatusCode: http.StatusForbidden, Message: "tracking plan is still connected to sources"},
			expected: ExitUpstream,
		},
		{
			name:     "403 for a feature nobody enabled",
			err:      &client.APIError{HTTPStatusCode: http.StatusForbidden, Message: client.FeatureFlagNotEnabledMessagePrefix},
			expected: ExitUpstream,
		},
		{
			// The API never answered, so there is no status to read. This is the case
			// a caller most needs told apart: nothing about the specs is wrong.
			name:     "connection refused",
			err:      &url.Error{Op: "Get", URL: "http://127.0.0.1:1/v2/workspace", Err: syscall.ECONNREFUSED},
			expected: ExitUpstream,
		},
		{
			name:     "host does not resolve",
			err:      fmt.Errorf("fetching workspace information: %w", &url.Error{Op: "Get", URL: "http://nope.invalid/", Err: &net.DNSError{Err: "no such host", IsNotFound: true}}),
			expected: ExitUpstream,
		},
		{
			name:     "the request outlived its deadline in transit",
			err:      &url.Error{Op: "Post", URL: "http://example.invalid/", Err: context.DeadlineExceeded},
			expected: ExitUpstream,
		},
		{
			// Ctrl-C is the user's doing, not the API's, and http wraps it in a
			// *url.Error like any other transport failure, so order matters here.
			name:     "the user interrupted the command",
			err:      &url.Error{Op: "Get", URL: "http://example.invalid/", Err: context.Canceled},
			expected: ExitError,
		},
		{
			name:     "a data-graph validation failure, raised by its own validator",
			err:      fmt.Errorf("validating: %w", dgvalidator.ErrValidationFailed),
			expected: ExitValidation,
		},
		{
			name:     "no token configured at all",
			err:      fmt.Errorf("initialising dependencies: %w", auth.ErrNotAuthenticated),
			expected: ExitAuth,
		},
		{
			name:     "upstream rejected the request",
			err:      &client.APIError{HTTPStatusCode: http.StatusBadRequest},
			expected: ExitUpstream,
		},
		{
			name:     "upstream unavailable",
			err:      &client.APIError{HTTPStatusCode: http.StatusBadGateway},
			expected: ExitUpstream,
		},
		{
			// An error status survives a body that broke off, so the auth failure
			// keeps its own code rather than reporting as an unreachable API.
			name:     "credentials whose error body broke off mid-read",
			err:      fmt.Errorf("listing sources: %w", &client.APIError{HTTPStatusCode: http.StatusUnauthorized, Message: "could not read error response from API: unexpected EOF"}),
			expected: ExitAuth,
		},
		{
			// A success response that broke off mid-read left no status to classify
			// on, which puts the caller where a refused connection does.
			name:     "response that broke off mid-read",
			err:      fmt.Errorf("listing sources: %w", fmt.Errorf("%w: %w", client.ErrIncompleteResponse, io.ErrUnexpectedEOF)),
			expected: ExitUpstream,
		},
		{
			// Nothing was sent, so this is not the API's failure. The client rejects
			// the URL when it is built, which is what keeps it out of *url.Error.
			name:     "base url with no scheme or host",
			err:      fmt.Errorf("creating client: %w", client.ErrInvalidBaseURL),
			expected: ExitError,
		},
		{
			// Anything unclassified keeps 1, so a caller that treats any non-zero
			// code as failure is unaffected. A caller testing for exactly 1 is not;
			// BREAKING_CHANGES.md says so.
			name:     "unclassified failure",
			err:      errors.New("something else went wrong"),
			expected: ExitError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, ExitCode(tt.err))
		})
	}
}

func TestFailureClass(t *testing.T) {
	const secret = "customer_email in /home/acme/specs"

	for _, tc := range []struct {
		name string
		err  error
		want string
	}{
		{"no error", nil, ""},
		{"validation", fmt.Errorf("%s: %w", secret, project.ErrValidationFailed), "validation"},
		{"validation printed as JSON", &SilentError{Err: project.ErrValidationFailed}, "validation"},
		{"data-graph validation", dgvalidator.ErrValidationFailed, "validation"},
		{"no token", auth.ErrNotAuthenticated, "auth"},
		{"rejected token", &client.APIError{HTTPStatusCode: http.StatusUnauthorized, Message: secret}, "auth"},
		{"conflict", fmt.Errorf("creating: %w", &client.APIError{HTTPStatusCode: http.StatusConflict, Message: secret}), "conflict"},
		{"bad request", &client.APIError{HTTPStatusCode: http.StatusBadRequest, Message: secret}, "upstream"},
		{"unreachable API", &url.Error{Op: "Get", URL: "http://127.0.0.1:1", Err: syscall.ECONNREFUSED}, "upstream"},
		{"interrupted", context.Canceled, "other"},
		{"anything else", errors.New(secret), "other"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, FailureClass(tc.err))
		})
	}
}
