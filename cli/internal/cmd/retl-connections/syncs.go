package retlconnection

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/api/client"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/spf13/cobra"
)

func newCmdSyncs() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "syncs",
		Short: "Inspect the sync history of a RETL connection",
		Args:  cobra.NoArgs,
	}

	cmd.AddCommand(newCmdSyncsList())
	cmd.AddCommand(newCmdSyncsView())

	return cmd
}

func newCmdSyncsList() *cobra.Command {
	var (
		limit      int
		page       int
		status     string
		since      time.Duration
		jsonOutput bool
	)

	cmd := &cobra.Command{
		Use:   "list <external-id>",
		Short: "List the runs of a RETL connection, newest first",
		Long: heredoc.Doc(`
			Shows the run history: what happened, how long it took, and how many
			rows moved.

			--status filters on the API's own run status (running, succeeded,
			failed), which is not always what the run is shown as. --status
			failed returns the runs shown as "aborted". A run shown as "failed"
			has the API status "succeeded", so --status succeeded includes it.
		`),
		Example: heredoc.Doc(`
			$ rudder-cli retl-connections syncs list customers-to-crm
			$ rudder-cli retl-connections syncs list customers-to-crm --limit 5
			$ rudder-cli retl-connections syncs list customers-to-crm --since 24h
			$ rudder-cli retl-connections syncs list customers-to-crm --json
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "json", V: jsonOutput},
					{K: "limit", V: limit},
				}...)
			}()

			if err = validateListFlags(status, limit, page, since); err != nil {
				return err
			}

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			connectionID, err := resolveConnection(cmd.Context(), d, args[0])
			if err != nil {
				return err
			}

			req := retlClient.ListSyncsRequest{Page: page, PerPage: limit, Status: retlClient.SyncStatus(status)}
			if since > 0 {
				req.StartedAfter = time.Now().Add(-since)
			}

			store := retlClient.NewRudderRETLStore(d.Client())
			syncs, err := store.ListSyncs(cmd.Context(), connectionID, req)
			if err != nil {
				return err
			}

			if jsonOutput {
				return printJSON(cmd, syncs)
			}

			// An empty table says nothing, so say why it is empty. Only an
			// unfiltered first page shows that the connection never ran.
			if len(syncs.Syncs) == 0 {
				if total := syncs.Paging.Total; total > 0 && (page-1)*limit >= total {
					fmt.Fprintf(cmd.OutOrStdout(), "page %d is past the last page: %d runs\n", page, total)
					return nil
				}
				if status == "" && since == 0 && page == 1 {
					fmt.Fprintf(cmd.OutOrStdout(), "%s has no runs yet\n", args[0])
					return nil
				}
				fmt.Fprintln(cmd.OutOrStdout(), "no runs match")
				return nil
			}

			fmt.Fprint(cmd.OutOrStdout(), renderSyncTable(syncs.Syncs, time.Now()))
			if syncs.Paging.Total > len(syncs.Syncs) {
				first := (page-1)*limit + 1
				fmt.Fprintf(cmd.OutOrStdout(), "\nshowing %d-%d of %d runs\n", first, first+len(syncs.Syncs)-1, syncs.Paging.Total)
			}
			return nil
		},
	}

	cmd.Flags().IntVar(&limit, "limit", 20, fmt.Sprintf("How many runs to show, from 1 to %d", maxPerPage))
	cmd.Flags().IntVar(&page, "page", 1, "Page of the history to show")
	cmd.Flags().StringVar(&status, "status", "", "Filter on the API run status: running, succeeded or failed (failed lists the runs shown as aborted)")
	cmd.Flags().DurationVar(&since, "since", 0, "Only runs started within this window, as a Go duration in hours, for example 168h")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")

	return cmd
}

func newCmdSyncsView() *cobra.Command {
	var jsonOutput bool

	cmd := &cobra.Command{
		Use:   "view <external-id> <run-id>",
		Short: "Show one run of a RETL connection in full",
		Long:  "Shows a single run, including the reason it failed. That reason is the point of this command, so it is never abbreviated.",
		Example: heredoc.Doc(`
			$ rudder-cli retl-connections syncs view customers-to-crm dannc59bjios73e2imjg
			$ rudder-cli retl-connections syncs view customers-to-crm dannc59bjios73e2imjg --json
		`),
		Args: cobra.ExactArgs(2),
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

			connectionID, err := resolveConnection(cmd.Context(), d, args[0])
			if err != nil {
				return err
			}

			store := retlClient.NewRudderRETLStore(d.Client())
			sync, err := store.GetSync(cmd.Context(), connectionID, args[1])
			if err != nil {
				// The API answers 500 for every run id it cannot resolve —
				// "invalid run id" for a malformed one and a bare "Internal
				// Server Error" for a well-formed one that does not exist — so
				// a typo is indistinguishable from an outage. Checking the
				// history turns the common case into something actionable.
				// DEX-923.
				var apiErr *client.APIError
				if !errors.As(err, &apiErr) || apiErr.HTTPStatusCode != http.StatusInternalServerError {
					return err
				}
				history, listErr := checkRecentHistory(cmd.Context(), store, connectionID, args[1])
				if listErr != nil || !history.absent {
					return err
				}
				// The server's error is kept, as this may still be an outage.
				if history.complete {
					return fmt.Errorf("run %q is not in the history of rETL connection %q; it may have just started: %w", args[1], args[0], err)
				}
				return fmt.Errorf("run %q is not among the latest %d runs of rETL connection %q; it may be older, or have just started: %w", args[1], history.returned, args[0], err)
			}

			if jsonOutput {
				return printJSON(cmd, sync)
			}
			fmt.Fprint(cmd.OutOrStdout(), renderSync(*sync, time.Now()))
			return nil
		},
	}

	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")

	return cmd
}

// maxPerPage is the most runs one history request returns.
const maxPerPage = 100

func validateListFlags(status string, limit, page int, since time.Duration) error {
	switch retlClient.SyncStatus(status) {
	case "", retlClient.SyncRunning, retlClient.SyncSucceeded, retlClient.SyncFailed:
	default:
		return fmt.Errorf("invalid --status %q: must be running, succeeded or failed", status)
	}
	if limit < 1 || limit > maxPerPage {
		return fmt.Errorf("invalid --limit %d: must be between 1 and %d", limit, maxPerPage)
	}
	if page < 1 {
		return fmt.Errorf("invalid --page %d: must be at least 1", page)
	}
	if since < 0 {
		return fmt.Errorf("invalid --since %s: must not be negative", since)
	}
	return nil
}

// recentHistory is what the latest page of runs says about one run.
type recentHistory struct {
	absent   bool
	returned int
	// complete says that page was the whole history.
	complete bool
}

// checkRecentHistory looks for the run in the connection's recent history, used only to
// tell a typo apart from a failing server.
func checkRecentHistory(ctx context.Context, store retlClient.RETLStore, connectionID, syncID string) (recentHistory, error) {
	page, err := store.ListSyncs(ctx, connectionID, retlClient.ListSyncsRequest{PerPage: maxPerPage})
	if err != nil {
		return recentHistory{}, err
	}
	for _, sync := range page.Syncs {
		if sync.ID == syncID {
			return recentHistory{}, nil
		}
	}
	return recentHistory{
		absent:   true,
		returned: len(page.Syncs),
		complete: page.Paging.Total <= len(page.Syncs),
	}, nil
}
