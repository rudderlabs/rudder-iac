package workspace

import (
	"context"
	"fmt"

	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/samber/lo"
	"github.com/spf13/cobra"
)

// sourceKinds are the rETL source resource types this command lists, in the
// order they are printed. Derived, so a new kind cannot be left out.
var sourceKinds = lo.Map(connection.SourceKinds, func(k connection.SourceKind, _ int) string {
	return k.ResourceType
})

// allKinds lists several resource types as one set, tagging every row with the
// kind it came from. Without the tag a merged list cannot say which rows are SQL
// models and which are tables.
type allKinds struct {
	provider lister.ListProvider
	kinds    []string
}

func (a allKinds) List(ctx context.Context, _ string, filters lister.Filters) ([]resources.ResourceData, error) {
	var all []resources.ResourceData
	for _, kind := range a.kinds {
		rs, err := a.provider.List(ctx, kind, filters)
		if err != nil {
			return nil, fmt.Errorf("listing %s: %w", kind, err)
		}
		for _, r := range rs {
			r["kind"] = kind
			all = append(all, r)
		}
	}
	return all, nil
}

func NewCmdRetlSource() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retl-sources",
		Short: "Manage RETL sources in the workspace",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newCmdListRetlSources())
	cmd.AddCommand(newCmdViewRetlSource())

	return cmd
}

func newCmdViewRetlSource() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "view <external-id>",
		Short: "Show one RETL source in full",
		Long:  "Shows what a source actually reads — its query or table, its primary key and the account it reads through — which is the part a list cannot show.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "json", V: jsonOutput},
				}...)
			}()

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			retlProvider := d.Providers().RETL
			row, err := findByExternalID(cmd.Context(), allKinds{provider: retlProvider, kinds: sourceKinds}, "retl-sources", args[0], "rETL source")
			if err != nil {
				return err
			}

			return lister.New(oneResource(row), lister.WithFormat(viewFormat(jsonOutput))).
				List(cmd.Context(), "retl-source", nil)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

func newCmdListRetlSources() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List RETL sources in the workspace",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			jsonOutput, _ := cmd.Flags().GetBool("json")

			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "json", V: jsonOutput},
				}...)
			}()

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			retlProvider := d.Providers().RETL

			format := lister.TableFormat
			if jsonOutput {
				format = lister.JSONFormat
			}
			l := lister.New(allKinds{provider: retlProvider, kinds: sourceKinds}, lister.WithFormat(format))

			return l.List(cmd.Context(), "retl-sources", nil)
		},
	}
	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}
