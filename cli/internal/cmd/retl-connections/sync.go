package retlconnection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/api/client"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/spf13/cobra"
)

// pollInterval is how often a waiting sync asks for its own status. Runs are
// measured in minutes, so anything tighter only adds load. A variable so tests
// can shorten it.
var pollInterval = 5 * time.Second

func newCmdSync() *cobra.Command {
	var (
		syncType   string
		wait       bool
		timeout    time.Duration
		jsonOutput bool
	)

	cmd := &cobra.Command{
		Use:   "sync <external-id>",
		Short: "Run a sync on a RETL connection",
		Long: heredoc.Doc(`
			Starts a sync and, unless --wait=false, follows it to a verdict.

			The exit code is zero only when the run finished with no rows failed:
			a run that completes with failed rows is reported as failed and
			exits non-zero.
		`),
		Example: heredoc.Doc(`
			$ rudder-cli retl-connections sync customers-to-crm
			$ rudder-cli retl-connections sync customers-to-crm --type incremental
			$ rudder-cli retl-connections sync customers-to-crm --wait=false
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			defer func() {
				telemetry.TrackCommand("retl-connections sync", err, []telemetry.KV{
					{K: "syncType", V: syncType},
					{K: "wait", V: wait},
					{K: "json", V: jsonOutput},
				}...)
			}()

			switch retlClient.SyncType(syncType) {
			case retlClient.SyncTypeFull, retlClient.SyncTypeIncremental:
			default:
				err = fmt.Errorf("invalid --type %q: must be full or incremental", syncType)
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

			store := retlClient.NewRudderRETLStore(d.Client())
			started, err := store.StartSync(cmd.Context(), connectionID, retlClient.SyncType(syncType))
			if err != nil {
				return err
			}

			if !wait {
				if jsonOutput {
					return printJSON(cmd, map[string]string{"syncId": started.SyncID})
				}
				fmt.Fprintf(cmd.OutOrStdout(), "sync %s started\n", started.SyncID)
				return nil
			}

			// Ctrl-C ends the wait with a message instead of killing the process.
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			// stderr, so --json output stays clean.
			fmt.Fprintf(cmd.ErrOrStderr(), "sync %s started\n", started.SyncID)

			sync, err := awaitSync(ctx, store, connectionID, started.SyncID, timeout)
			if err != nil {
				return err
			}

			if jsonOutput {
				if err = printJSON(cmd, sync); err != nil {
					return err
				}
			} else {
				fmt.Fprint(cmd.OutOrStdout(), renderSync(*sync, time.Now()))
			}

			// The run finishing is not the same as the data arriving, so the
			// exit code follows the outcome rather than the API's status.
			if !sync.Delivered() {
				err = fmt.Errorf("sync %s %s", sync.ID, sync.Outcome())
				return err
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&syncType, "type", string(retlClient.SyncTypeFull), "Sync type: full or incremental")
	cmd.Flags().BoolVar(&wait, "wait", true, "Wait for the sync to reach a verdict")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Minute, "How long to wait before giving up on a running sync")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "Output as JSON")

	return cmd
}

func newCmdStop() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stop <external-id>",
		Short: "Stop the sync running on a RETL connection",
		Long:  "Cancels the run in progress. Without it, a sync started from the CLI could not be cancelled from the CLI.",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var err error
			defer func() {
				telemetry.TrackCommand("retl-connections stop", err)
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
			if err = store.StopSync(cmd.Context(), connectionID); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "stop requested for %s\n", args[0])
			return nil
		},
	}

	return cmd
}

// awaitSync polls until the run reaches a verdict.
func awaitSync(ctx context.Context, store retlClient.RETLStore, connectionID, syncID string, timeout time.Duration) (*retlClient.Sync, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var lastErr error
	for {
		sync, err := store.GetSync(ctx, connectionID, syncID)
		if err == nil && sync.Status != retlClient.SyncRunning {
			return sync, nil
		}

		// A 4xx will not fix itself. Anything else is retried, because the API
		// answers 500 for a run that has not reached the history yet.
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatusCode >= 400 && apiErr.HTTPStatusCode < 500 {
			return nil, fmt.Errorf("waiting for sync %s: %w", syncID, err)
		}
		// A request cut short by our own deadline says nothing about the API.
		if ctx.Err() == nil {
			lastErr = err
		}

		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil, fmt.Errorf("stopped waiting, sync %s keeps running remotely: %w", syncID, ctx.Err())
			}
			if lastErr != nil {
				return nil, fmt.Errorf("sync %s did not finish within %s; it may still be running: %w", syncID, timeout, lastErr)
			}
			return nil, fmt.Errorf("sync %s did not finish within %s; it is still running", syncID, timeout)
		case <-ticker.C:
		}
	}
}

func printJSON(cmd *cobra.Command, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(b))
	return nil
}
