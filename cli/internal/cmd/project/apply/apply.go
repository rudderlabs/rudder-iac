package apply

import (
	"context"
	"fmt"
	"net/url"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
	"github.com/rudderlabs/rudder-iac/cli/internal/syncer"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"github.com/spf13/cobra"
)

var (
	applyLog = logger.New("root", logger.Attr{
		Key:   "cmd",
		Value: "apply",
	})
)

func NewCmdApply() *cobra.Command {
	var (
		deps      app.Deps
		p         project.Project
		workspace *client.Workspace
		location  string
		dryRun    bool
		confirm   bool
		rotate    bool
		varFiles  []string
	)

	cmd := &cobra.Command{
		Use:   "apply",
		Short: "Apply project configuration changes",
		Long: heredoc.Doc(`
			Applies the project configuration changes to the RudderStack workspace associated with your access token.
			This includes creating, updating, or deleting resources based on
			the differences between local configuration and the workspace resources.
		`),
		Example: heredoc.Doc(`
			$ rudder-cli apply --location </path/to/dir or file>
			$ rudder-cli apply --location </path/to/dir or file> --dry-run
			$ rudder-cli apply --location </path/to/dir or file> --confirm=false
		`),
		PreRunE: func(cmd *cobra.Command, args []string) (err error) {
			deps, err = app.NewDeps()
			if err != nil {
				return fmt.Errorf("initialising dependencies: %w", err)
			}

			workspace, err = deps.Client().Workspaces.GetByAuthToken(context.Background())
			if err != nil {
				return fmt.Errorf("fetching workspace information: %w", err)
			}
			telemetry.SetWorkspace(workspace)

			printWorkspaceBanner(workspace, deps.Client().URL(""))

			projectOpts, err := app.NewProjectOptions(varFiles)
			if err != nil {
				return err
			}
			projectOpts = append(projectOpts, project.WithWorkspaceID(workspace.ID))

			p = deps.NewProject(projectOpts...)

			// Load and validate the project configuration
			if err := p.Load(location); err != nil {
				return fmt.Errorf("loading and validating project: %w", err)
			}

			if project.HasLegacySpecs(p.Specs()) {
				ui.PrintDeprecationWarning(project.LegacySpecDeprecationWarning)
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) (err error) {
			applyLog.Debug("apply", "location", location, "dryRun", dryRun, "confirm", confirm)
			applyLog.Debug("identifying changes for the upstream catalog")

			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
					{K: "location", V: location},
					{K: "dryRun", V: dryRun},
					{K: "confirm", V: confirm},
				}...)
			}()

			// Get resource graph to understand dependencies
			graph, err := p.ResourceGraph()
			if err != nil {
				return fmt.Errorf("getting resource graph: %w", err)
			}

			options := []syncer.Option{
				syncer.WithDryRun(dryRun),
				syncer.WithAskConfirmation(confirm),
				syncer.WithReporter(app.SyncReporter()),
				syncer.WithConcurrency(config.GetConfig().Concurrency.Syncer),
			}

			// Create syncer to handle the changes
			s, err := syncer.New(deps.CompositeProvider(), workspace, options...)
			if err != nil {
				return err
			}

			// Apply the changes
			ctx := context.Background()
			if !rotate {
				ui.Printf("%s\n", ui.GreyedOut("Secrets are not applied (--rotate-secrets=false)."))
				ctx = secret.WithoutRotation(ctx)
			}

			err = s.Sync(ctx, graph)
			if err != nil {
				return fmt.Errorf("syncing resources: %w", err)
			}

			if dryRun {
				applyLog.Info("Dry run completed. No changes were applied.")
			} else {
				applyLog.Info("Successfully applied all changes")
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&location, "location", "l", ".", "Path to the directory containing the project files or a specific file")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "Only show the changes without applying them")
	cmd.Flags().BoolVar(&confirm, "confirm", true, "Confirm changes before applying them")
	cmd.Flags().BoolVar(&rotate, "rotate-secrets", true, "Send secrets in updates; set to false to leave existing secrets untouched")
	cmd.Flags().StringArrayVar(&varFiles, "var-file", nil, "Path to a variable file ending in .vars.yaml or .vars.yml (repeatable; later files take priority)")

	return cmd
}

// printWorkspaceBanner names the workspace the apply is about to touch, so a run
// against the wrong token is visible before any change is planned.
func printWorkspaceBanner(workspace *client.Workspace, apiURL string) {
	ui.Printf(
		"%s %s %s",
		ui.Color("Workspace:", ui.ColorBlue),
		ui.Bold(workspace.Name),
		ui.GreyedOut("("+workspace.ID+")"),
	)
	if workspace.Region != "" {
		ui.Printf("  %s %s", ui.Color("Region:", ui.ColorBlue), ui.Bold(workspace.Region))
	}
	ui.Printf("\n")
	if apiURL != client.BASE_URL {
		// A custom URL can carry credentials in userinfo, query, or fragment.
		endpoint := "(invalid URL)"
		if parsed, err := url.Parse(apiURL); err == nil && parsed.Scheme != "" && parsed.Host != "" {
			endpoint = (&url.URL{Scheme: parsed.Scheme, Host: parsed.Host, Path: parsed.Path, RawPath: parsed.RawPath}).String()
		}
		ui.Printf("%s %s\n", ui.Color("API:", ui.ColorBlue), ui.GreyedOut(endpoint))
	}
}
