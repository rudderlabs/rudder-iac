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
		Long:  "Shows the connection's endpoints by ID and name, whether it is enabled, its schedule, sync behaviour, identifiers, mappings, event, constants, object, cursor column and most recent run. The destination config and sync settings are not shown, and 'retl-connections syncs list' shows earlier runs.",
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
			var (
				id, _ = row[0]["id"].(string)
				store = retlClient.NewRudderRETLStore(d.Client())
			)
			conn, err := store.GetConnection(cmd.Context(), id)
			if err != nil {
				return err
			}
			addConnectionDetails(row[0], conn)

			// The history is newest first, so one row is the most recent run.
			history, err := store.ListSyncs(cmd.Context(), id, retlClient.ListSyncsRequest{PerPage: 1})
			if err != nil {
				warnLookup("get the connection's last run, so it is not shown", err)
			} else {
				row[0]["lastRun"] = lastRun(history.Syncs)
			}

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
	row["identifiers"] = emptyIfNil(conn.Identifiers)
	row["mappings"] = emptyIfNil(conn.Mappings)
	row["constants"] = emptyIfNil(conn.Constants)
	row["createdAt"] = conn.CreatedAt
	row["updatedAt"] = conn.UpdatedAt
	if conn.Event != nil {
		row["event"] = conn.Event
	}
	if conn.Object != "" {
		row["object"] = conn.Object
	}
	if conn.CursorColumn != "" {
		row["cursorColumn"] = conn.CursorColumn
	}
}

// emptyIfNil keeps an unset list as [] in --json, so a script can loop over it.
func emptyIfNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// lastRun describes a connection's most recent run in the terms of 'syncs list':
// the outcome rather than the API status, which calls a run that dropped rows
// "succeeded".
func lastRun(syncs []retlClient.Sync) map[string]any {
	if len(syncs) == 0 {
		return map[string]any{"outcome": "no runs yet"}
	}
	sync := syncs[0]
	run := map[string]any{
		"id":        sync.ID,
		"outcome":   sync.Outcome(),
		"startedAt": sync.StartedAt,
		"rows": map[string]any{
			"changed":   sync.Metrics.Changed.Total,
			"delivered": sync.Metrics.Succeeded.Total,
			"failed":    sync.Metrics.Failed.Total,
		},
	}
	if !sync.FinishedAt.IsZero() {
		run["finishedAt"] = sync.FinishedAt
	}
	if sync.Error != "" {
		run["error"] = sync.Error
	}
	return run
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
