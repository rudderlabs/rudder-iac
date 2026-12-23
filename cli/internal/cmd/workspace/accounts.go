package workspace

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/sqlmodel"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/workspace"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/spf13/cobra"
)

func NewCmdAccounts() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "accounts",
		Short: "Manage accounts in the workspace",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newCmdListAccounts())
	cmd.AddCommand(newCmdViewAccount())

	// Both browser-handoff commands are hidden until the experimental flag is
	// on, like the sources group: the surface is still experimental.
	oauthAccountCmds = []*cobra.Command{newCmdCreateAccount(), newCmdReauthorizeAccount()}
	for _, c := range oauthAccountCmds {
		cmd.AddCommand(c)
	}

	return cmd
}

// oauthAccountCmds is the commands UnhideOAuthAccounts shows. Config is read
// after the tree is built, so the flag cannot be checked where they are made.
var oauthAccountCmds []*cobra.Command

// UnhideOAuthAccounts lists the browser-handoff commands in --help. Called from
// the root command once the experimental flag has been read.
func UnhideOAuthAccounts() {
	for _, cmd := range oauthAccountCmds {
		cmd.Hidden = false
	}
}

func newCmdViewAccount() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "view <external-id>",
		Short: "Show one account in full",
		Long: heredoc.Doc(`
			Shows an account's definition, its non-secret options and the rETL sources
			that use it. SQL model and table sources are the ones looked up.

			Secret values are never shown. A known secret key that the API sends
			back in the options is masked. For a definition the CLI does not
			manage, every option value is masked.
		`),
		Args: cobra.ExactArgs(1),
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

			row, err := findByExternalID(cmd.Context(), d.Providers().Workspace, workspace.AccountResourceType, args[0], "account")
			if err != nil {
				return err
			}

			if err := maskOptions(row[0]); err != nil {
				return err
			}

			id, _ := row[0]["id"].(string)
			sources, err := sourcesUsing(cmd.Context(), allKinds{provider: d.Providers().RETL, kinds: sourceKinds}, id)
			if err != nil {
				warnLookup("list the rETL sources that use this account", err)
			} else {
				row[0]["sources"] = sources
			}

			return lister.New(oneResource(row), lister.WithFormat(viewFormat(jsonOutput))).
				List(cmd.Context(), workspace.AccountResourceType, nil)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

// sourcesUsing names the rETL sources that read through an account, managed or
// not.
func sourcesUsing(ctx context.Context, p lister.ListProvider, accountID string) ([]map[string]any, error) {
	rows, err := p.List(ctx, "retl-sources", nil)
	if err != nil {
		return nil, err
	}

	used := []map[string]any{}
	for _, row := range rows {
		if row[sqlmodel.AccountIDKey] != accountID {
			continue
		}
		source := map[string]any{"name": row["name"], "kind": row["kind"]}
		if externalID, _ := row[externalIDKey].(string); externalID != "" {
			source[externalIDKey] = externalID
		}
		used = append(used, source)
	}
	return used, nil
}

// maskOptions replaces an account row's raw options with a copy that is safe to
// print.
func maskOptions(row resources.ResourceData) error {
	raw, ok := row["options"].(json.RawMessage)
	if !ok || len(raw) == 0 {
		return nil
	}
	var options map[string]any
	// Numbers stay as written: as a float64, a large ID loses precision.
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&options); err != nil {
		return fmt.Errorf("reading account options: %w", err)
	}
	definition, _ := row["definition"].(map[string]string)
	row["options"] = accounts.MaskOptions(definition["name"], options)
	return nil
}

func newCmdListAccounts() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List accounts in the workspace",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			category, _ := cmd.Flags().GetString("category")
			accountType, _ := cmd.Flags().GetString("type")
			jsonOutput, _ := cmd.Flags().GetBool("json")

			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "category", V: category},
					{K: "type", V: accountType},
					{K: "json", V: jsonOutput},
				}...)
			}()

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			p := d.Providers().Workspace
			format := lister.TableFormat
			if jsonOutput {
				format = lister.JSONFormat
			}
			l := lister.New(p, lister.WithFormat(format))

			filters := make(lister.Filters)
			if category != "" {
				filters["category"] = category
			}
			if accountType != "" {
				filters["type"] = accountType
			}

			return l.List(cmd.Context(), workspace.AccountResourceType, filters)
		},
	}

	cmd.Flags().String("category", "", "Filter by account category")
	cmd.Flags().String("type", "", "Filter by account type")
	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}
