package validator

import (
	"errors"
	"fmt"
	"slices"

	dgClient "github.com/rudderlabs/rudder-iac/api/client/datagraph"
)

// RunStatus indicates whether validation was executed or skipped
type RunStatus int

const (
	RunStatusExecuted    RunStatus = iota
	RunStatusNoResources
)

// ResourceValidation holds the validation result for a single resource
type ResourceValidation struct {
	ID           string
	URN          string
	DisplayName  string
	ResourceType string // "model" or "relationship"
	Issues       []dgClient.ValidationIssue
	Err          error
}

// HasErrors returns true if there are any error-severity issues or an execution error
func (rv *ResourceValidation) HasErrors() bool {
	if rv.Err != nil {
		return true
	}
	for _, issue := range rv.Issues {
		if issue.Severity == "error" {
			return true
		}
	}
	return false
}

// HasWarnings returns true if there are any warning-severity issues
func (rv *ResourceValidation) HasWarnings() bool {
	for _, issue := range rv.Issues {
		if issue.Severity == "warning" {
			return true
		}
	}
	return false
}

// completionError returns a non-nil error if the validation has errors,
// used to signal task failure in progress reporting.
func (rv *ResourceValidation) completionError() error {
	if rv.Err != nil {
		return rv.Err
	}
	if rv.HasErrors() {
		return fmt.Errorf("validation errors found")
	}
	return nil
}

// ValidationReport holds all validation results for a run
type ValidationReport struct {
	Status    RunStatus
	Resources []*ResourceValidation
}

// HasErrors returns true if any resource has errors
func (vr *ValidationReport) HasErrors() bool {
	for _, r := range vr.Resources {
		if r.HasErrors() {
			return true
		}
	}
	return false
}

// failure turns a finished report into the error the caller classifies on.
//
// A validate call that never reached a verdict lands in ResourceValidation.Err,
// so a report holding one is not a statement about the specs: returning
// ErrValidationFailed for it would exit 2 and send the caller editing specs that
// are fine, when the API was down or the token was refused. Those errors go back
// as themselves, and the exit code comes from the *client.APIError inside.
func (vr *ValidationReport) failure() error {
	var errs []error
	for _, r := range vr.Resources {
		if r.Err != nil {
			errs = append(errs, r.Err)
		}
	}
	if len(errs) > 0 {
		return errors.Join(errs...)
	}

	if vr.HasErrors() {
		return ErrValidationFailed
	}

	return nil
}

// ResourcesByType returns resources filtered by type, sorted by URN
func (vr *ValidationReport) ResourcesByType(resourceType string) []*ResourceValidation {
	var result []*ResourceValidation
	for _, r := range vr.Resources {
		if r.ResourceType == resourceType {
			result = append(result, r)
		}
	}
	slices.SortFunc(result, func(a, b *ResourceValidation) int {
		if a.URN < b.URN {
			return -1
		}
		if a.URN > b.URN {
			return 1
		}
		return 0
	})
	return result
}
