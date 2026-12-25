package telemetry

import (
	"fmt"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/rudderlabs/rudder-iac/cli/internal/telemetry"
	"github.com/spf13/cobra"
)

var log = logger.New("telemetry")

var telemetryCmd = &cobra.Command{
	Use:   "telemetry",
	Short: "Manage telemetry settings",
	Long: heredoc.Doc(`
		Manage telemetry settings for the CLI.
		
		Telemetry helps us understand how the CLI is being used and helps us improve it.
		It is on until you turn it off. The data collected includes:
		- The commands you run, their flags, and whether they fail
		- For a failure, its class (validation, auth, conflict, upstream or
		  other) and the ids of the validation rules that failed
		- Whether a person, a coding agent or a CI job ran the command, or
		  unknown when there is nothing to tell by
		- The CLI version and a random installation id
		- The CI service, coding agent or agent skill running the CLI, if any
		- Your RudderStack workspace, when the command signs in
		- A session id: random, and replaced after 30 minutes without a command
		  and on auth login and logout. API requests carry it in a header, so
		  RudderStack can match these events to the account of the access token
		- A project id: a keyed hash of your project directory, where the key
		  stays on this machine. The directory itself is never collected

		The contents of your spec files, error messages, resource and workspace
		names, your access token and your secrets are never collected.
		Learn more: https://github.com/rudderlabs/rudder-iac#telemetry
		
		Use 'status' to check current telemetry settings
		Use 'enable' or 'disable' to modify telemetry collection
		RUDDERSTACK_CLI_TELEMETRY_DISABLED=true or DO_NOT_TRACK=1 (https://donottrack.sh/) also turns it off
	`),
}

var telemetryEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable telemetry",
	Long:  "Enable telemetry collection to help improve the CLI",
	RunE: func(cmd *cobra.Command, args []string) error {
		telemetry.EnableTelemetry()
		log.Info("telemetry has been enabled")
		return nil
	},
}

var telemetryDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable telemetry",
	Long:  "Disable telemetry collection",
	RunE: func(cmd *cobra.Command, args []string) error {
		telemetry.DisableTelemetry()
		log.Info("telemetry has been disabled")
		return nil
	},
}

var telemetryStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current telemetry status",
	Long:  "Display whether telemetry collection is currently enabled or disabled",
	RunE: func(cmd *cobra.Command, args []string) error {
		status := "enabled"

		if config.GetConfig().Telemetry.Disabled {
			status = "disabled"
		}

		fmt.Printf("telemetry is currently %s\n", status)
		return nil
	},
}

func NewCmdTelemetry() *cobra.Command {
	telemetryCmd.AddCommand(telemetryEnableCmd)
	telemetryCmd.AddCommand(telemetryDisableCmd)
	telemetryCmd.AddCommand(telemetryStatusCmd)

	return telemetryCmd
}
