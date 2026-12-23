package lister

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
)

// OutputFormat determines how the lister should format its output.
type OutputFormat string

const (
	// JSONFormat outputs each resource as a JSON object on a new line.
	JSONFormat OutputFormat = "json"
	// TableFormat outputs resources in a human-readable table.
	TableFormat OutputFormat = "table"
	// DetailedFormat outputs each resource with all its details.
	DetailedFormat OutputFormat = "details"
)

// Filters represents a generic way to pass key-value filter criteria.
type Filters map[string]string

type Lister struct {
	Provider     ListProvider
	Format       OutputFormat
	ColumnWidths map[string]int
}

type ListOption func(*Lister)

func WithFormat(format OutputFormat) ListOption {
	return func(l *Lister) {
		l.Format = format
	}
}

func WithColumnWidths(widths map[string]int) ListOption {
	return func(l *Lister) {
		l.ColumnWidths = widths
	}
}

type ListProvider interface {
	List(ctx context.Context, resourceType string, filters Filters) ([]resources.ResourceData, error)
}

func (l *Lister) List(ctx context.Context, resourceType string, filters Filters) error {
	ui.StartSpinner(fmt.Sprintf("Fetching %s...", resourceType))
	rs, err := l.Provider.List(ctx, resourceType, filters)
	ui.StopSpinner()
	if err != nil {
		return err
	}

	switch l.Format {
	case JSONFormat:
		return printResourcesAsJSON(rs)
	case TableFormat:
		return printTableWithDetails(rs, l.ColumnWidths)
	case DetailedFormat:
		return printResourceDetails(rs)
	default:
		return fmt.Errorf("unknown output format: %s", l.Format)
	}
}

// printResourceDetails prints every field of each resource, the way the table's
// details pane does, and needs no terminal. Values are printed as they are, so
// SQL keeps its operators and line breaks.
func printResourceDetails(rs []resources.ResourceData) error {
	for i, r := range rs {
		if i > 0 {
			ui.Println()
		}
		ui.Print(ui.FormattedMap(r))
	}
	return nil
}

func printResourcesAsJSON(resources []resources.ResourceData) error {
	for _, r := range resources {
		b, err := json.Marshal(r)
		if err != nil {
			return err
		}
		fmt.Println(string(b))
	}
	return nil
}

func New(p ListProvider, opts ...ListOption) *Lister {
	l := &Lister{
		Provider:     p,
		Format:       TableFormat,
		ColumnWidths: map[string]int{},
	}
	for _, opt := range opts {
		opt(l)
	}
	return l
}
