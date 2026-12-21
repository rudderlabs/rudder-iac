// Package sources holds the `sources` command group: a local listener
// that captures the events an app sends, and the commands that read them.
package sources

import (
	"github.com/spf13/cobra"

	"github.com/rudderlabs/rudder-iac/cli/internal/devlisten"
)

func NewCmdSources() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sources",
		Short: "Capture and inspect the events an app sends",
		Long:  devlisten.Guide,
		Args:  groupArgs,
		RunE:  showHelp,
	}

	cmd.AddCommand(newCmdListen())
	cmd.AddCommand(newCmdEvents())

	cmd.SetFlagErrorFunc(func(c *cobra.Command, err error) error {
		return fail(c, &usageError{message: err.Error(), next: c.CommandPath() + " --help"})
	})

	return cmd
}

// showHelp is the RunE of a group. Without it Cobra prints help and exits 0
// for any argument, a mistyped subcommand included.
func showHelp(cmd *cobra.Command, _ []string) error {
	return cmd.Help()
}
