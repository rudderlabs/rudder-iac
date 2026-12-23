package workspace

import (
	"context"
	"fmt"
	"strings"

	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/sqlmodel"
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
	// oneLineSQL puts each query on one line, for the list table's details pane.
	// It is never set where the SQL is read back, because folding lines moves
	// code into a "--" comment.
	oneLineSQL bool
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
			if config, ok := r["config"].(map[string]any); ok && a.oneLineSQL {
				if sql, ok := config[sqlmodel.SQLKey].(string); ok {
					config[sqlmodel.SQLKey] = strings.Join(strings.Fields(sql), " ")
				}
			}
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
		Short: "Show one RETL source",
		Long:  "Shows a source's definition: the query or table it reads, and the account it reads through by name and ID. The fields depend on the kind of source.",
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

			if accountID, ok := row[0][sqlmodel.AccountIDKey].(string); ok && accountID != "" {
				account, err := d.Client().Accounts.Get(cmd.Context(), accountID)
				if err != nil {
					warnLookup("get the source's account, so only its ID is shown", err)
				} else {
					row[0]["accountName"] = account.Name
				}
			}

			return lister.New(oneResource(row), lister.WithFormat(viewFormat(jsonOutput))).
				List(cmd.Context(), "retl-source", nil)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

// sourceListing is what 'list' prints for the output asked for. Only the table
// folds the SQL.
func sourceListing(p lister.ListProvider, jsonOutput bool) (allKinds, lister.OutputFormat) {
	if jsonOutput {
		return allKinds{provider: p, kinds: sourceKinds}, lister.JSONFormat
	}
	return allKinds{provider: p, kinds: sourceKinds, oneLineSQL: true}, lister.TableFormat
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

			sources, format := sourceListing(retlProvider, jsonOutput)
			l := lister.New(sources, lister.WithFormat(format))

			return l.List(cmd.Context(), "retl-sources", nil)
		},
	}
	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}
