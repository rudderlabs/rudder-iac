package workspace

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/spf13/cobra"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
)

// accountDeleteStore is the slice of the accounts API the command uses.
type accountDeleteStore interface {
	Get(ctx context.Context, id string) (*client.Account, error)
	Delete(ctx context.Context, id string) error
}

func newCmdDeleteAccount() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "delete <account-id>",
		Short: "Delete an account from the workspace",
		Long: `Delete an account by its remote id, as 'workspace accounts list' prints it.

The command shows the account's name, type and id and asks for confirmation.
The delete cannot be undone. Pass --yes to skip the prompt in scripts.

The API refuses to delete an account that sources, destinations or data graphs
still use, and the command prints its message. It also refuses an account that a
project manages, so state does not drift: remove the account from the spec and
run 'rudder-cli apply' instead.`,
		Example: `  rudder-cli workspace accounts delete 2abcDEF
  rudder-cli workspace accounts delete 2abcDEF --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			yes, _ := cmd.Flags().GetBool("yes")

			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "yes", V: yes},
				}...)
			}()

			d, err := app.NewDeps()
			if err != nil {
				return err
			}

			confirm := ui.Confirm
			if !ui.IsTerminal() {
				confirm = func(string) (bool, error) {
					return false, errors.New("cannot ask for confirmation without a terminal: pass --yes to delete without a prompt")
				}
			}

			return deleteAccount(cmd.Context(), d.Client().Accounts, cmd.OutOrStdout(), confirm, args[0], yes)
		},
	}

	cmd.Flags().BoolP("yes", "y", false, "Delete without asking for confirmation")

	return cmd
}

func deleteAccount(ctx context.Context, store accountDeleteStore, out io.Writer, confirm func(string) (bool, error), id string, yes bool) error {
	account, err := store.Get(ctx, id)
	if err != nil {
		var apiErr *client.APIError
		if errors.As(err, &apiErr) && apiErr.HTTPStatusCode == http.StatusNotFound {
			return fmt.Errorf("account %q not found: run 'rudder-cli workspace accounts list' to see the account ids", id)
		}
		return fmt.Errorf("getting account %q: %w", id, err)
	}

	// A managed account would be recreated by the next apply, or leave state
	// pointing at nothing, so the spec has to change first.
	if account.ExternalID != "" {
		return fmt.Errorf("account %q (%s) is managed by a project as %q: remove it from the spec and run 'rudder-cli apply' instead",
			id, account.Name, account.ExternalID)
	}

	fmt.Fprintf(out, "Name: %s\nType: %s\nID:   %s\n", account.Name, account.Definition.Type, account.ID)

	if !yes {
		ok, err := confirm(fmt.Sprintf("Delete account %q? This cannot be undone.", account.Name))
		if err != nil {
			return err
		}
		if !ok {
			fmt.Fprintln(out, "Cancelled, nothing was deleted.")
			return nil
		}
	}

	if err := store.Delete(ctx, id); err != nil {
		return fmt.Errorf("deleting account %q: %w", id, provider.ExplainBlockingAccountUsage(err))
	}

	fmt.Fprintf(out, "Deleted account %q.\n", account.Name)
	return nil
}
