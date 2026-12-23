package workspace

import (
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/lister"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/spf13/cobra"
)

func NewCmdRetlConnections() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "retl-connections",
		Short: "Manage RETL connections in the workspace",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newCmdListRetlConnections())
	cmd.AddCommand(newCmdViewRetlConnection())

	return cmd
}

func newCmdViewRetlConnection() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "view <external-id>",
		Short: "Show one RETL connection",
		Long:  "Shows the connection's endpoints by ID and name, whether it is enabled, its schedule, sync behaviour, identifiers, mappings, event, constants, object and cursor column. The destination config, sync settings and run history are not shown.",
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
			row, err := findByExternalID(cmd.Context(), retlProvider, connection.ResourceType, args[0], "rETL connection")
			if err != nil {
				return err
			}

			// The list rows stay short, so what only the view shows is read here.
			id, _ := row[0]["id"].(string)
			conn, err := retlClient.NewRudderRETLStore(d.Client()).GetConnection(cmd.Context(), id)
			if err != nil {
				return err
			}
			addConnectionDetails(row[0], conn)

			return lister.New(oneResource(row), lister.WithFormat(viewFormat(jsonOutput))).
				List(cmd.Context(), connection.ResourceType, nil)
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")
	return cmd
}

// addConnectionDetails adds the fields only a view shows. destinationConfig is
// left out on purpose: each integration defines it, so it cannot be vouched free
// of secrets.
func addConnectionDetails(row resources.ResourceData, conn *retlClient.RETLConnection) {
	row["schedule"] = conn.Schedule
	row["syncBehaviour"] = conn.SyncBehaviour
	row["identifiers"] = conn.Identifiers
	row["mappings"] = conn.Mappings
	row["event"] = conn.Event
	row["constants"] = conn.Constants
	row["createdAt"] = conn.CreatedAt
	row["updatedAt"] = conn.UpdatedAt
	if conn.Object != "" {
		row["object"] = conn.Object
	}
	if conn.CursorColumn != "" {
		row["cursorColumn"] = conn.CursorColumn
	}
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
