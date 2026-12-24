package model

import (
	transformations "github.com/rudderlabs/rudder-iac/api/client/transformations"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/specs"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider/handler"
)

// TransformationSpec is an alias to the spec package type
type TransformationSpec = specs.TransformationSpec

// TransformationResource represents the input data for a transformation
type TransformationResource struct {
	ID          string                     `json:"id" mapstructure:"id"`
	Name        string                     `json:"name" mapstructure:"name"`
	Description string                     `json:"description" mapstructure:"description"`
	Language    string                     `json:"language" mapstructure:"language"`
	Code        string                     `json:"code" mapstructure:"code"` // Resolved from inline or file
	Tests       []specs.TransformationTest `json:"-" mapstructure:"-"`       // Excluded from state comparison (local test-only field)
	// File is where Code was read from, empty for inline code. The "-" tags
	// keep it out of the apply diff: moving a file changes nothing upstream.
	File string `json:"-" mapstructure:"-" projectpath:"file"`
}

// TransformationState represents the output state from the remote system
// Contains computed fields (remote ID, version ID)
type TransformationState struct {
	ID        string `json:"id"`                 // Remote ID
	VersionID string `json:"versionId"`          // Remote version ID
	Modified  bool   `json:"-" mapstructure:"-"` // Used to determine if it is modified during plan operations
}

// RemoteTransformation wraps transformations.Transformation to implement RemoteResource interface
type RemoteTransformation struct {
	*transformations.Transformation
}

// Metadata implements the RemoteResource interface
func (r RemoteTransformation) Metadata() handler.RemoteResourceMetadata {
	return handler.RemoteResourceMetadata{
		ID:          r.ID,
		ExternalID:  r.ExternalID,
		Name:        r.Name,
		WorkspaceID: r.WorkspaceID,
	}
}
