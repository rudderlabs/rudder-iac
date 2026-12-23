package workspace

import (
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
)

// externalIDKey is the field every managed resource carries to name itself in a
// spec. A view addresses resources the way an author wrote them, not by the
// remote id, which is what sync, stop and syncs view already do.
const externalIDKey = "externalId"

// findByExternalID picks one resource out of a kind's listing. The providers
// expose no get-by-external-id, and adding one to every provider to save a
// listing would be a larger change than the feature is worth; a workspace's
// listing of a single kind is small.
//
// ponytail: lists and filters client-side; add a provider-level lookup if a
// workspace ever holds enough of one kind for this to matter.
func findByExternalID(
	ctx context.Context,
	p lister.ListProvider,
	resourceType, externalID, label string,
) ([]resources.ResourceData, error) {
	// Unmanaged resources list an empty external id, so an empty argument would
	// match one of them.
	if externalID == "" {
		return nil, fmt.Errorf("external id of the %s must not be empty", label)
	}

	// Only managed rows can match. Asking for them alone also keeps an unmanaged
	// resource that cannot be decoded from breaking the lookup.
	rows, err := p.List(ctx, resourceType, lister.Filters{"hasExternalId": "true"})
	if err != nil {
		return nil, err
	}

	var found []resources.ResourceData
	for _, row := range rows {
		if row[externalIDKey] == externalID {
			found = append(found, row)
		}
	}
	switch len(found) {
	case 0:
		return nil, fmt.Errorf("no %s with external id %q in this workspace", label, externalID)
	case 1:
		return found, nil
	}

	matches := make([]string, 0, len(found))
	for _, row := range found {
		kind, ok := row["kind"]
		if !ok {
			kind = label
		}
		matches = append(matches, fmt.Sprintf("%v %v", kind, row["id"]))
	}
	return nil, fmt.Errorf("external id %q matches more than one resource: %s", externalID, strings.Join(matches, ", "))
}

// oneResource adapts a single row back to the lister, so a view renders through
// the same formatter as a list and --json emits the same object shape.
type oneResource []resources.ResourceData

func (o oneResource) List(context.Context, string, lister.Filters) ([]resources.ResourceData, error) {
	return o, nil
}

// warnLookup reports a failed lookup of something a view only adds to what it
// was asked for, so the view still prints.
func warnLookup(what string, err error) {
	fmt.Fprintln(os.Stderr, ui.Warning(fmt.Sprintf("could not %s: %s", what, err)))
}

// viewFormat maps the --json flag onto the detailed renderer, which unlike the
// table needs no TTY.
func viewFormat(jsonOutput bool) lister.OutputFormat {
	if jsonOutput {
		return lister.JSONFormat
	}
	return lister.DetailedFormat
}
