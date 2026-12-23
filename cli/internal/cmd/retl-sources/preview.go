package retlsource

import (
	"fmt"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/previewer"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/renderer"
	"github.com/spf13/cobra"
)

func newCmdPreview() *cobra.Command {
	var (
		location    string
		limit       int
		jsonOutput  bool
		interactive bool
		varFiles    []string
	)

	cmd := &cobra.Command{
		Use:   "preview <external-id>",
		Short: "Preview a RETL source (SQL model or table)",
		Long:  "Preview a RETL source (SQL model or warehouse table) to see the data structure and sample rows. s3 table sources have no query to preview.",
		Example: heredoc.Doc(`
			$ rudder-cli retl-sources preview my-model
			$ rudder-cli retl-sources preview my-model --location ./project --limit 5
			$ rudder-cli retl-sources preview my-model --interactive=false
			$ rudder-cli retl-sources preview my-model --json
			$ rudder-cli retl-sources preview my-model --var-file prod.vars.yaml
		`),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "json", V: jsonOutput},
					{K: "interactive", V: interactive},
					{K: "limit", V: limit},
				}...)
			}()

			if len(args) == 0 {
				return fmt.Errorf("retl-source external id is required")
			}
			externalID := args[0]

			// Checked below the defer so a rejected limit is still tracked, and before
			// NewDeps so no API call is made.
			if err := validatePreviewLimit(limit); err != nil {
				return err
			}

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			projectOpts, err := app.NewProjectOptions(varFiles)
			if err != nil {
				return err
			}

			// Under --json stdout holds only the rows, so the diagnostics the
			// load renders, warnings included, go to stderr.
			if jsonOutput {
				projectOpts = append(projectOpts, project.WithRenderer(renderer.NewTextRenderer(cmd.ErrOrStderr())))
			}

			p := d.NewProject(projectOpts...)
			if err := p.Load(location); err != nil {
				return fmt.Errorf("loading project: %w", err)
			}

			graph, err := p.ResourceGraph()
			if err != nil {
				return fmt.Errorf("getting resource graph: %w", err)
			}
			resource, err := findSource(graph, externalID)
			if err != nil {
				return err
			}
			resourceData, err := resolveAccountRef(cmd.Context(), d.Client().Accounts, resource.Data())
			if err != nil {
				return err
			}
			resourceType := resource.Type()

			// Get the RETL provider
			retlProvider := d.Providers().RETL
			opts := []previewer.PreviewerOpts{}
			opts = append(opts, previewer.WithJson(jsonOutput))
			opts = append(opts, previewer.WithLimit(limit))
			opts = append(opts, previewer.WithInteractive(interactive))
			previewer := previewer.New(retlProvider, opts...)

			return previewer.Preview(cmd.Context(), externalID, resourceType, resourceData)
		},
	}

	cmd.Flags().StringVarP(&location, "location", "l", ".", "Path to the project directory")
	cmd.Flags().StringArrayVar(&varFiles, "var-file", nil, "Path to a variable file ending in .vars.yaml or .vars.yml (repeatable; later files take priority)")
	cmd.Flags().BoolVarP(&jsonOutput, "json", "j", false, "Output preview rows as JSON")
	cmd.Flags().IntVar(&limit, "limit", 10, fmt.Sprintf("Number of rows to preview (%d-%d)", minPreviewLimit, maxPreviewLimit))
	cmd.Flags().BoolVar(&interactive, "interactive", true, "Enable interactive table display")

	return cmd
}

// The upper bound mirrors rudder-sources' MAX_ROW_LIMIT_IN_PREVIEW, which
// otherwise rejects the preview only after it has been submitted. 0 is excluded
// because the API client omits it from the request, so the server applies its
// own default instead of the requested row count.
const (
	minPreviewLimit = 1
	maxPreviewLimit = 100
)

func validatePreviewLimit(limit int) error {
	if limit < minPreviewLimit || limit > maxPreviewLimit {
		return fmt.Errorf("--limit must be between %d and %d, got %d", minPreviewLimit, maxPreviewLimit, limit)
	}
	return nil
}
