package validator

import (
	"errors"
	"net/http"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	dgClient "github.com/rudderlabs/rudder-iac/api/client/datagraph"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// What Validate returns decides the exit code, and the two failures a report can
// hold are not the same failure: issues are a verdict on the specs, while an Err
// means no verdict was reached. Returning ErrValidationFailed for both told the
// caller to fix specs that were fine whenever the API was down or the token was
// refused.
func TestValidationReportFailure(t *testing.T) {
	apiErr := &client.APIError{HTTPStatusCode: http.StatusInternalServerError}

	errorIssue := dgClient.ValidationIssue{Severity: "error"}
	warningIssue := dgClient.ValidationIssue{Severity: "warning"}

	t.Run("clean", func(t *testing.T) {
		report := &ValidationReport{Resources: []*ResourceValidation{
			{ID: "user", Issues: []dgClient.ValidationIssue{warningIssue}},
		}}
		assert.NoError(t, report.failure())
	})

	t.Run("issues are a verdict on the specs", func(t *testing.T) {
		report := &ValidationReport{Resources: []*ResourceValidation{
			{ID: "user", Issues: []dgClient.ValidationIssue{errorIssue}},
		}}
		assert.ErrorIs(t, report.failure(), ErrValidationFailed)
	})

	t.Run("an unreached verdict goes back as its own error", func(t *testing.T) {
		report := &ValidationReport{Resources: []*ResourceValidation{
			{ID: "user", Err: apiErr},
		}}

		err := report.failure()

		require.ErrorIs(t, err, apiErr, "cmderrors.ExitCode reads the status off this")
		assert.NotErrorIs(t, err, ErrValidationFailed, "the specs were never judged")
	})

	t.Run("every unreached verdict is carried, issues alongside", func(t *testing.T) {
		report := &ValidationReport{Resources: []*ResourceValidation{
			{ID: "user", Err: apiErr},
			{ID: "cart", Issues: []dgClient.ValidationIssue{errorIssue}},
			{ID: "order", Err: errors.New("unknown resource type: widget")},
		}}

		err := report.failure()

		require.ErrorIs(t, err, apiErr)
		assert.ErrorContains(t, err, "unknown resource type: widget")
		assert.NotErrorIs(t, err, ErrValidationFailed)
	})
}
