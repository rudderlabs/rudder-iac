package workspace

import (
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/spf13/cobra"
)

func NewCmdRetlConnections() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retl-connections",
		Short: "Manage RETL connections in the workspace",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newCmdListRetlConnections())

	return cmd
}

func newCmdListRetlConnections() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List RETL connections in the workspace",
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

			format := lister.TableFormat
			if jsonOutput {
				format = lister.JSONFormat
			}
			l := lister.New(d.Providers().RETL, lister.WithFormat(format))

			return l.List(cmd.Context(), connection.ResourceType, nil)
		},
	}
	cmd.Flags().Bool("json", false, "Output as JSON")

	return cmd
}
