package graph

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/rudderlabs/rudder-iac/cli/internal/app"
	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/rudderlabs/rudder-iac/cli/internal/project"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/loader"
	"github.com/rudderlabs/rudder-iac/cli/internal/projectgraph"
	"github.com/rudderlabs/rudder-iac/cli/internal/validation/renderer"
	"github.com/spf13/cobra"
)

var graphLog = logger.New("root", logger.Attr{
	Key:   "cmd",
	Value: "graph",
})

// errDisabled names both variables, because the per-flag one is ignored without
// the umbrella one.
var errDisabled = errors.New("this command is experimental: set RUDDERSTACK_CLI_EXPERIMENTAL=true and RUDDERSTACK_X_GRAPH=true")

func NewCmdGraph() *cobra.Command {
	var (
		location string
		varFiles []string
	)

	cmd := &cobra.Command{
		Use:   "graph",
		Short: "Print the project's resource graph and diagnostics as JSON (experimental)",
		Long: heredoc.Doc(`
			Loads the project, builds its resource graph and prints the resources,
			their dependencies and any validation diagnostics as a single JSON
			document on stdout.

			Each node carries the resource's resolved data, with references
			replaced by URNs. Each edge names the field in that data that
			creates it. File paths are relative to the project directory.

			Only fields that RudderStack defines as secret are masked, such as
			an account password, and a masked value of 8 or more characters
			still shows its last 4. A variable used in any other field, or
			quoted in a diagnostic, is printed in full. Treat the output as
			sensitive if your specs put a secret in such a field, for example
			a token inside a URL.

			The graph holds only what the project's files declare. Resources
			that exist in the workspace but not in the files are left out, and
			nothing shows whether a resource has been applied or has drifted.
			"import" on a node lists the remote IDs the files link it to.

			Like 'validate', this command needs no credentials and never calls
			the RudderStack API. Every variable the specs use must be defined,
			or the graph is empty and "diagnostics" lists what is missing.

			A project that fails validation still produces output, so the exit
			code is zero whenever the JSON was written. Check "diagnostics" for
			errors before relying on the graph. After a "project/load-failed"
			error the graph is incomplete.

			This command is EXPERIMENTAL and its output may change. To enable
			it, set both:
			  RUDDERSTACK_CLI_EXPERIMENTAL=true
			  RUDDERSTACK_X_GRAPH=true
		`),
		Example: heredoc.Doc(`
			$ rudder-cli graph --location ./specs
			$ rudder-cli graph | jq '.nodes[] | select(.type == "event")'
		`),
		Args:   cobra.NoArgs,
		Hidden: true,
		PreRunE: func(*cobra.Command, []string) error {
			if !config.GetConfig().ExperimentalFlags.Graph {
				return errDisabled
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) (err error) {
			graphLog.Debug("graph", "location", location)

			defer func() {
				telemetry.TrackCommand(telemetry.CommandName(cmd), err)
			}()

			payload, err := load(location, varFiles)
			if err != nil {
				return err
			}

			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent("", "  ")
			// Transformation code is unreadable with its operators escaped.
			encoder.SetEscapeHTML(false)
			if err := encoder.Encode(payload); err != nil {
				return fmt.Errorf("encoding graph: %w", err)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&location, "location", "l", ".", "Path to the directory containing the project files or a specific file")
	cmd.Flags().StringArrayVar(&varFiles, "var-file", nil, "Path to a variable file ending in .vars.yaml or .vars.yml (repeatable; later files take priority)")
	return cmd
}

func load(location string, varFiles []string) (projectgraph.Payload, error) {
	// Loading by absolute path gives every reported path the same prefix, which
	// Build then removes, however the user spelled the location.
	location, err := filepath.Abs(location)
	if err != nil {
		return projectgraph.Payload{}, fmt.Errorf("resolving location: %w", err)
	}

	// The loader does not follow a symlink given as the location itself: it would
	// load nothing and report no problem. A location that does not exist at all is
	// left for the loader to report.
	if resolved, err := filepath.EvalSymlinks(location); err == nil {
		// The loader goes by file name, so a link named like a spec keeps its name
		// when its target is not.
		if !isSpecFile(location) || isSpecFile(resolved) || isDir(resolved) {
			location = resolved
		}
	} else if _, statErr := os.Lstat(location); statErr == nil {
		return projectgraph.Payload{}, fmt.Errorf("resolving location: %w", err)
	}

	root := location
	if _, err := os.Stat(location); err == nil && !isDir(location) {
		root = filepath.Dir(location)
	}

	deps, err := app.NewOfflineDeps()
	if err != nil {
		return projectgraph.Payload{}, fmt.Errorf("initialising dependencies: %w", err)
	}

	projectOpts, err := app.NewProjectOptions(varFiles)
	if err != nil {
		return projectgraph.Payload{}, err
	}

	capture := renderer.NewCaptureRenderer()
	p := deps.NewProject(append(projectOpts, project.WithRenderer(capture))...)

	// A load failure is the normal case for an editor: the user is mid-edit.
	// The reasons are already in the captured diagnostics, so keep going and
	// report them in the payload rather than aborting. The error itself stays out
	// of the log file, because it can quote the value of a variable.
	if err := p.Load(location); err != nil {
		graphLog.Debug("project load reported failures")
	}

	// Empty on a project that failed syntax validation, since no spec was ever
	// loaded into the providers.
	graph, err := p.ResourceGraph()
	if err != nil {
		graphLog.Debug("no resource graph was built")
		graph = nil
	}

	payload, err := projectgraph.Build(graph, capture.Diagnostics(), sourceLocations(p), importIDs(p), app.GetVersion(), root)
	if err != nil {
		return projectgraph.Payload{}, fmt.Errorf("building graph output: %w", err)
	}
	return payload, nil
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func isSpecFile(path string) bool {
	extension := filepath.Ext(path)
	return extension == loader.ExtensionYAML || extension == loader.ExtensionYML
}

// sourceLocations pulls per-URN positions off the project when it tracks them,
// and returns nothing when it does not, so the payload degrades to a graph
// without file positions rather than failing.
func sourceLocations(p project.Project) map[string]projectgraph.Location {
	locator, ok := p.(project.SourceLocator)
	if !ok {
		return nil
	}

	locations := make(map[string]projectgraph.Location)
	for urn, loc := range locator.SourceLocations() {
		locations[urn] = projectgraph.Location{
			File:   loc.File,
			Line:   loc.Line,
			Column: loc.Column,
		}
	}

	return locations
}

func importIDs(p project.Project) map[string][]projectgraph.ImportID {
	locator, ok := p.(project.SourceLocator)
	if !ok {
		return nil
	}

	imports := make(map[string][]projectgraph.ImportID)
	for urn, ids := range locator.ImportIDs() {
		for _, id := range ids {
			imports[urn] = append(imports[urn], projectgraph.ImportID(id))
		}
	}
	return imports
}
