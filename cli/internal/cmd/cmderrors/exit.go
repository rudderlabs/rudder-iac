package cmderrors

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/auth"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	dgvalidator "github.com/rudderlabs/rudder-iac/cli/internal/providers/datagraph/validator"
)

// Exit codes. A caller, a CI step or an agent driving the CLI, needs to know
// which of these happened without reading prose on stderr, because prose is the
// one thing we reserve the right to reword.
//
// 1 stays the unclassified failure, so a caller that treats any non-zero code as
// failure is unaffected. A caller testing for exactly 1 is not: validation, auth
// and API failures all used to exit 1. See BREAKING_CHANGES.md.
const (
	ExitOK         = 0
	ExitError      = 1 // unclassified failure
	ExitValidation = 2 // the project's specs are wrong; fix them and retry
	ExitAuth       = 3 // credentials missing, expired, or lacking permission
	// ExitUpstream covers everything the API would not or could not do, which is
	// not the same as "retry later": a 400, 404, 409 or 422, and a 403 refusing a
	// business rule, all land here and none of them is fixed by waiting.
	ExitUpstream = 4
)

// ExitCode classifies err into one of the codes above.
//
// One error can carry more than one signal: data-graphs validate joins what its
// resources returned, so a run can hold both a verdict against the specs and a
// call the API refused. The order of the checks below is the precedence, most
// specific first, and it is a contract rather than an accident: the specs being
// wrong outranks everything, because it is the one failure the caller fixes
// without leaving their editor, and a status outranks a transport failure,
// because a request that got an answer is not an unreachable API. Among several
// API errors the first wins, which is the lowest resource URN, since the plan is
// sorted. Giving auth precedence over a server error there would mean walking the
// whole error tree, and which of the two a caller should act on first is not
// clear enough to pay for that.
//
// Classification goes by error type and HTTP status. The one exception is the
// 403 split, which rests on APIError.PermissionDenied() matching "permission" in
// the message, because the control plane gives us no other signal: it answers
// 403 both for a token without the right permission and for a business rule it
// will not break. If the backend rewords that message, permission 403s move from
// ExitAuth to ExitUpstream, and the fix belongs in PermissionDenied().
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}

	if errors.Is(err, project.ErrValidationFailed) || errors.Is(err, dgvalidator.ErrValidationFailed) {
		return ExitValidation
	}

	// The pre-flight "no token configured" failure never reaches the API, so it
	// never produces an APIError to classify.
	if errors.Is(err, auth.ErrNotAuthenticated) {
		return ExitAuth
	}

	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		if apiErr.HTTPStatusCode == http.StatusUnauthorized || apiErr.PermissionDenied() {
			return ExitAuth
		}
		return ExitUpstream
	}

	// The user pressing Ctrl-C is not an upstream failure. This has to come first:
	// net/http reports the cancellation as a *url.Error too.
	if errors.Is(err, context.Canceled) {
		return ExitError
	}

	// A request that got no usable response: connection refused, DNS failure, TLS
	// failure, timeout, or a body that broke off mid-read. There is no status to
	// read, which is exactly when a caller most needs to know the API could not
	// serve the request rather than that its specs are wrong. net/http returns the
	// transport failures as *url.Error, a deadline that expired in transit
	// included, and an API too slow to answer is one that could not serve the
	// request.
	//
	// *url.Error does not cover a base URL with no scheme or host: the client
	// rejects that when it is built, because nothing was sent and the fault is in
	// the local configuration, not upstream.
	var urlErr *url.Error
	if errors.As(err, &urlErr) || errors.Is(err, client.ErrIncompleteResponse) {
		return ExitUpstream
	}

	return ExitError
}

// FailureClass names the kind of failure err is, for telemetry. It follows
// ExitCode, so an event and the exit code never disagree, and splits a 409 out
// of ExitUpstream, because a conflict is with something already in the
// workspace. The name is one of a fixed set and holds none of err's text. It
// returns "" for a nil err.
func FailureClass(err error) string {
	switch ExitCode(err) {
	case ExitOK:
		return ""
	case ExitValidation:
		return "validation"
	case ExitAuth:
		return "auth"
	case ExitUpstream:
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == http.StatusConflict {
			return "conflict"
		}
		return "upstream"
	default:
		return "other"
	}
}
