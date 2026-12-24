package cmd

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/kyokomi/emoji/v2"
	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/auth"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/cmderrors"
	datagraphPkg "github.com/rudderlabs/rudder-iac/cli/internal/cmd/datagraph"
	d "github.com/rudderlabs/rudder-iac/cli/internal/cmd/debug"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/docs"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/experimental"
	importcmd "github.com/rudderlabs/rudder-iac/cli/internal/cmd/import"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/project/apply"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/project/destroy"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/project/graph"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/project/migrate"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/project/validate"
	retlconnection "github.com/rudderlabs/rudder-iac/cli/internal/cmd/retl-connections"
	retlsource "github.com/rudderlabs/rudder-iac/cli/internal/cmd/retl-sources"
	sourcescmd "github.com/rudderlabs/rudder-iac/cli/internal/cmd/sources"
	telemetryCmd "github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/trackingplan"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/transformations"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/typer"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/workspace"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/rudderlabs/rudder-iac/cli/internal/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
	log     = logger.New("root")
)

func recovery() {
	if r := recover(); r != nil {
		// Always log to file
		log.Error("panic detected", "error", r)
		log.Error(string(debug.Stack()))

		// If debug mode is enabled, show detailed panic info in console and exit
		if viper.GetBool("debug") {
			fmt.Println("\n🔍 Debug Mode: Panic Details")
			fmt.Printf("Error: %v\n", r)
			fmt.Println("\nStack Trace:")
			fmt.Println(string(debug.Stack()))
			os.Exit(1)
		}

		// In non-debug mode, show the simple error message and exit
		fmt.Println(emoji.Sprintf("\n:skull:Oops! Unexpected error occurred. Please contact tech support.\n"))
		os.Exit(1)
	}
}

var (
	debugCmd        *cobra.Command
	experimentalCmd *cobra.Command
	graphCmd        *cobra.Command
	datagraphCmd    *cobra.Command
)

func init() {
	cobra.OnInitialize(initConfig)
	cobra.OnInitialize(initLogger)
	cobra.OnInitialize(initAppDependencies)
	cobra.OnInitialize(initTelemetry)

	rootCmd.PersistentFlags().StringVarP(
		&cfgFile,
		"config",
		"c",
		config.DefaultConfigFile(),
		fmt.Sprintf("config file (default is '%s')", config.DefaultConfigFile()),
	)

	// Add subcommands to the root command
	rootCmd.AddCommand(auth.NewCmdAuth())
	rootCmd.AddCommand(trackingplan.NewCmdTrackingPlan())
	rootCmd.AddCommand(telemetryCmd.NewCmdTelemetry())
	rootCmd.AddCommand(workspace.NewCmdWorkspace())
	rootCmd.AddCommand(importcmd.NewCmdImport())
	rootCmd.AddCommand(retlsource.NewCmdRetlSources())
	rootCmd.AddCommand(retlconnection.NewCmdRetlConnections())

	rootCmd.AddCommand(apply.NewCmdApply())
	rootCmd.AddCommand(validate.NewCmdValidate())
	graphCmd = graph.NewCmdGraph()
	rootCmd.AddCommand(graphCmd)
	rootCmd.AddCommand(destroy.NewCmdDestroy())
	rootCmd.AddCommand(migrate.NewCmdMigrate())

	debugCmd = d.NewCmdDebug()
	experimentalCmd = experimental.NewCmdExperimental()

	rootCmd.AddCommand(debugCmd)
	rootCmd.AddCommand(experimentalCmd)

	rootCmd.AddCommand(sourcescmd.NewCmdSources())

	rootCmd.AddCommand(typer.NewCmdTyper())
	rootCmd.AddCommand(transformations.NewCmdTransformations())
	rootCmd.AddCommand(docs.NewCmdDocs())

	datagraphCmd = datagraphPkg.NewCmdDataGraph()
	rootCmd.AddCommand(datagraphCmd)

	// Must run after every command is registered.
	telemetryCmd.TrackPreRunFailures(rootCmd, trackedCommands)
}

func initConfig() {
	config.InitConfig(cfgFile)

	// only add debug command if enabled in config
	if config.GetConfig().Debug {
		debugCmd.Hidden = false
	}

	// reading this property from viper directly as it is not exposed in Config,
	// in order to avoid confusion between Experimental and ExperimentalFlags when used to toggle experimental features
	if viper.GetBool("experimental") {
		experimentalCmd.Hidden = false
	}

	if config.GetConfig().ExperimentalFlags.OAuthAccounts {
		workspace.UnhideOAuthAccounts()
	}

	if config.GetConfig().ExperimentalFlags.Graph {
		graphCmd.Hidden = false
	}
}

func initLogger() {
	if config.GetConfig().Debug {
		logger.SetLogLevel(slog.LevelDebug)
	}
}

func initAppDependencies() {
	app.Initialise(rootCmd.Version)
}

func initTelemetry() {
	telemetry.Initialise(rootCmd.Version)
}

func SetVersion(v string) {
	rootCmd.Version = v
}

// trackedCommands are the commands whose RunE reports its own result through
// telemetry.TrackCommand. TestTrackedCommandsMatchRunEReporters keeps the list
// in step with the code.
var trackedCommands = []string{
	"apply",
	"auth login",
	"auth logout",
	"data-graphs validate",
	"destroy",
	"docs destination",
	"docs source",
	"graph",
	"import retl-sources",
	"import workspace",
	"migrate",
	"retl-connections stop",
	"retl-connections sync",
	"retl-connections syncs list",
	"retl-connections syncs view",
	"retl-sources preview",
	"retl-sources validate",
	"transformations show-default-events",
	"transformations test",
	"typer generate",
	"typer snapshot",
	"validate",
	"workspace accounts create",
	"workspace accounts list",
	"workspace accounts reauthorize",
	"workspace accounts view",
	"workspace event-stream-sources list",
	"workspace info",
	"workspace retl-connections list",
	"workspace retl-connections view",
	"workspace retl-sources list",
	"workspace retl-sources view",
	"workspace tracking-plans list",
}

var rootCmd = &cobra.Command{
	Use:   "rudder-cli",
	Short: "Rudder CLI",
	Long: heredoc.Doc(`
		Rudder is a CLI tool for managing your projects.

		Exit codes:
		  0  success
		  1  unclassified failure
		  2  validation failed; correct the specs and retry
		  3  not authenticated, or the token lacks permission
		  4  the API rejected the request, could not serve it, or was unreachable
	`),
	SilenceUsage:  true,
	SilenceErrors: true, // We will handle errors directly in Execute
	Run: func(cmd *cobra.Command, args []string) {
		cmd.Help()
	},
}

// Execute runs the root command. If the command returns an error, it is printed
// to stderr and the process exits with a code classifying the failure. See
// cmderrors.ExitCode. Errors wrapped in SilentError skip the stderr output; the
// command is expected to have already communicated the failure through its
// primary output (e.g., JSON to stdout).
func Execute() {
	defer recovery()

	if err := rootCmd.Execute(); err != nil {
		// Reports the input cobra rejects before any hook runs, when nothing else did.
		telemetryCmd.TrackInvalidInput(rootCmd, os.Args[1:], err, trackedCommands)

		var silent *cmderrors.SilentError
		if !errors.As(err, &silent) {
			ui.PrintError(withLoginHint(err))
		}
		os.Exit(cmderrors.ExitCode(err))
	}
}

// withLoginHint points a user whose token was rejected at the fix.
func withLoginHint(err error) error {
	var apiErr *client.APIError
	if !errors.As(err, &apiErr) || apiErr.HTTPStatusCode != http.StatusUnauthorized {
		return err
	}
	// The env var outranks a browser login, so a new login alone would not help.
	if os.Getenv(config.AccessTokenEnvVar) != "" {
		return fmt.Errorf("%w\nThe access token in %s was rejected. Unset it or replace it.", err, config.AccessTokenEnvVar)
	}
	return fmt.Errorf("%w\nThe access token was rejected. Run `rudder-cli auth login` to sign in again.", err)
}
