package core

import (
	"fmt"
	"os"

	"github.com/rudderlabs/rudder-iac/typer/plan"
)

// Warning is a non-fatal generation issue.
type Warning struct {
	Message string
	// FailsStrict is set when the warning reports an event left out of the
	// generated code, which fails a strict run. A strict run counts these
	// warnings as the events it skipped, so each skipped event warns once.
	FailsStrict bool
}

// Warn reports non-fatal generation issues. It is a hook so callers such as the CLI can
// render warnings their own way without generators depending on a UI package.
var Warn = func(w Warning) { fmt.Fprintln(os.Stderr, "Warning:", w.Message) }

// SectionHint ends the warning for an event rule skipped for its section with
// the sections its event type takes, or is "" for an event type with none.
func SectionHint(t plan.EventType) string {
	switch t {
	case plan.EventTypeTrack, plan.EventTypePage, plan.EventTypeScreen:
		return fmt.Sprintf(": %s takes %q", t, plan.IdentitySectionProperties)
	case plan.EventTypeIdentify, plan.EventTypeGroup:
		return fmt.Sprintf(": %s takes %q or %q", t, plan.IdentitySectionTraits, plan.IdentitySectionContextTraits)
	}
	return ""
}

// File represents a generated file
type File struct {
	// Path relative to the output directory
	Path string
	// Content is the file content
	Content string
}

// Generator defines the interface for platform-specific code generators
type Generator interface {
	// Generate produces code files from a tracking plan
	Generate(plan *plan.TrackingPlan, options GenerateOptions, platformOptions any) ([]*File, error)

	// DefaultOptions returns the default platform-specific options, in a platform-specific struct
	// By convetion, fields in the returned struct should have `mapstructure` tags for proper mapping
	// from string key-value pairs to struct fields, as well as `description` tags for documentation purposes
	DefaultOptions() any
}

// GenerateOptions contains configuration for code generation
type GenerateOptions struct {
	RudderCLIVersion string
	Platform         string
	OutputPath       string
	Strict           bool              // Fail without writing files when an event is skipped; read by the CLI, not by generators
	PlatformOptions  map[string]string // Platform-specific options map (e.g., KotlinOptions)
}
