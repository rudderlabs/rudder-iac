package cmderrors

import (
	"errors"
	"net/http"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
)

// Exit codes. A caller, a CI step or an agent driving the CLI, needs to know
// whether to fix the specs and retry, re-authenticate, or back off and try
// again later. Prose on stderr cannot be branched on; these can.
//
// 1 stays the unclassified failure, so a caller that treats any non-zero code as
// failure is unaffected. A caller testing for exactly 1 is not: a validation
// failure used to exit 1 and now exits 2. See BREAKING_CHANGES.md.
const (
	ExitOK         = 0
	ExitError      = 1 // unclassified failure
	ExitValidation = 2 // the project's specs are wrong; fix them and retry
	ExitAuth       = 3 // credentials missing, expired, or lacking permission
	ExitUpstream   = 4 // the API rejected or could not serve the request
)

// ExitCode classifies err into one of the codes above.
//
// Classification is by error type and HTTP status only, never by matching
// message text: messages get reworded, and a caller branching on a code we
// derived from prose would break silently when they do.
func ExitCode(err error) int {
	if err == nil {
		return ExitOK
	}

	if errors.Is(err, project.ErrValidationFailed) {
		return ExitValidation
	}

	var apiErr *client.APIError
	if errors.As(err, &apiErr) {
		// 401 is always credentials. 403 is not: the control plane also returns it
		// for business-rule refusals (a tracking plan still connected to sources)
		// and for a disabled feature, and sending those to ExitAuth would tell the
		// caller to re-authenticate when no token change can help. APIError owns
		// that distinction, so ask it rather than matching the message here.
		if apiErr.HTTPStatusCode == http.StatusUnauthorized || apiErr.PermissionDenied() {
			return ExitAuth
		}
		return ExitUpstream
	}

	// The pre-flight "no token configured" failure never reaches the API, so it
	// never produces an APIError to classify.
	if errors.Is(err, app.ErrNotAuthenticated) {
		return ExitAuth
	}

	return ExitError
}
