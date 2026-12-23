package retlconnection

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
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

// statusInterval is how often a waiting sync says it is still waiting, so a
// long run does not look hung.
var statusInterval = 30 * time.Second

// requestTimeout bounds one status request, so a hung one does not use up the
// whole wait.
var requestTimeout = 30 * time.Second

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
			exits non-zero. With --wait=false, a zero exit code means only that
			the sync started.
		`),
		Example: heredoc.Doc(`
			$ rudder-cli retl-connections sync customers-to-crm
			$ rudder-cli retl-connections sync customers-to-crm --type full
			$ rudder-cli retl-connections sync customers-to-crm --wait=false
		`),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			// What the user typed is only reported when it is a known type.
			reportedType := syncType
			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "type", V: reportedType},
					{K: "json", V: jsonOutput},
				}...)
			}()

			switch retlClient.SyncType(syncType) {
			case "", retlClient.SyncTypeFull, retlClient.SyncTypeIncremental:
			default:
				reportedType = "unknown"
				return fmt.Errorf("invalid --type %q: must be full or incremental", syncType)
			}
			if timeout <= 0 {
				return errors.New("--timeout must be greater than zero")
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

			sync, err := awaitSync(ctx, store, connectionID, started.SyncID, timeout, cmd.ErrOrStderr())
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
				reason := sync.Error
				if reason == "" && sync.Outcome() == retlClient.OutcomeFailed {
					reason = fmt.Sprintf("%d rows failed", sync.Metrics.Failed.Total)
				}
				if reason != "" {
					return fmt.Errorf("sync %s %s: %s", sync.ID, sync.Outcome(), reason)
				}
				return fmt.Errorf("sync %s %s", sync.ID, sync.Outcome())
			}
			return nil
		},
	}

	cmd.Flags().StringVar(&syncType, "type", "", "Sync type: full or incremental. The API runs an incremental sync when not set")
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
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err)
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

// awaitSync polls until the run reaches a verdict, reporting to progress while
// it waits.
func awaitSync(ctx context.Context, store retlClient.RETLStore, connectionID, syncID string, timeout time.Duration, progress io.Writer) (*retlClient.Sync, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	var (
		lastErr    error
		status     = retlClient.SyncStatus("status unknown")
		started    = time.Now()
		reportedAt = started
	)
	for {
		requestCtx, cancelRequest := context.WithTimeout(ctx, requestTimeout)
		sync, err := store.GetSync(requestCtx, connectionID, syncID)
		cancelRequest()
		if err == nil && sync.Status != retlClient.SyncRunning {
			return sync, nil
		}

		if err != nil && !retryable(err) {
			return nil, fmt.Errorf("waiting for sync %s: %w", syncID, err)
		}
		// A request cut short by our own deadline says nothing about the API.
		if ctx.Err() == nil {
			lastErr = err
		}
		if err == nil {
			status = sync.Status
		}
		if ctx.Err() == nil && time.Since(reportedAt) >= statusInterval {
			reportedAt = time.Now()
			line := fmt.Sprintf("sync %s: %s, %s elapsed", syncID, status, compactDuration(time.Since(started)))
			if lastErr != nil {
				line += fmt.Sprintf(" (last check failed: %s)", lastErr)
			}
			fmt.Fprintln(progress, line)
		}

		select {
		case <-ctx.Done():
			if errors.Is(ctx.Err(), context.Canceled) {
				return nil, fmt.Errorf("stopped waiting, sync %s keeps running remotely: %w", syncID, ctx.Err())
			}
			state := "it may still be running"
			if status == retlClient.SyncRunning {
				state = "it is still running"
			}
			err := fmt.Errorf("sync %s did not finish within %s; %s", syncID, timeout, state)
			if lastErr != nil {
				err = fmt.Errorf("%w: %w", err, lastErr)
			}
			return nil, err
		case <-ticker.C:
		}
	}
}

// retryable reports whether asking again can help. A run that has not reached
// the history yet answers 500 today, and 404 if the API follows its docs.
func retryable(err error) bool {
	if errors.Is(err, retlClient.ErrInvalidResponse) {
		return false
	}

	var apiErr *client.APIError
	if !errors.As(err, &apiErr) {
		return true
	}
	switch apiErr.HTTPStatusCode {
	case http.StatusNotFound, http.StatusRequestTimeout, http.StatusTooManyRequests:
		return true
	}
	return apiErr.HTTPStatusCode < 400 || apiErr.HTTPStatusCode >= 500
}

func printJSON(cmd *cobra.Command, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	fmt.Fprintln(cmd.OutOrStdout(), string(b))
	return nil
}
