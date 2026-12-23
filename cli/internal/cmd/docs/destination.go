package docs

import (
	"fmt"

	"github.com/MakeNowJust/heredoc/v2"
	"github.com/spf13/cobra"

	"github.com/rudderlabs/rudder-iac/cli/internal/cmd/telemetry"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/builtin"
	"github.com/rudderlabs/rudder-iac/cli/internal/specdocs"
)

func newCmdDestination() *cobra.Command {
	var (
		source  string
		id      string
		version int64
	)

	cmd := &cobra.Command{
		Use:   "destination [<type>]",
		Short: "Print the config a destination type accepts",
		Long: heredoc.Doc(`
			Prints a destination type's config keys, allowed values, defaults, secret keys and connection
			modes, read from the definitions compiled into this rudder-cli, so it matches what validate and
			apply accept. Without a type it lists every type. With --source and --id it also names each
			secret's variable and prints a spec to start from.
		`),
		Example: heredoc.Doc(`
			$ rudder-cli docs destination webhook --source javascript --id storefront-webhook --json
		`),
		// RunE checks the arguments, so that a wrong count fails with the
		// JSON document --json asks for, not with cobra's text.
		Args: cobra.ArbitraryArgs,
	}
	resolveFormat := formatFlags(cmd)

	cmd.RunE = func(cmd *cobra.Command, args []string) (err error) {
		var destType string
		if len(args) > 0 {
			destType = args[0]
		}
		given := cmd.Flags().Changed
		format, formatErr := resolveFormat()
		registry, registryErr := builtin.NewRegistry(true)

		defer func() {
			// Only registered types and known source types are reported, so
			// free text a user typed never reaches telemetry; the ID never does.
			reportedType := ""
			if destType != "" {
				reportedType = unknownValue
				if registry != nil && registry.IsSupported(destType) {
					reportedType = destType
				}
			}
			reportedSource := source
			if given("source") && !specdocs.IsSourceType(source) {
				reportedSource = unknownValue
			}
			telemetry.TrackCommand(telemetry.CommandName(cmd), err, []telemetry.KV{
				{K: "type", V: reportedType},
				{K: "format", V: reportedFormat(format)},
				{K: "source", V: reportedSource},
				{K: "listing", V: len(args) == 0},
				{K: "has_id", V: given("id")},
			}...)
		}()

		if registryErr != nil {
			return fmt.Errorf("building destination registry: %w", registryErr)
		}

		var (
			out        = cmd.OutOrStdout()
			cliVersion = cmd.Root().Version
			docs       = specdocs.NewDestinations(registry)
		)

		switch {
		case formatErr != nil:
			return fail(out, format, cliVersion, formatErr)
		case len(args) > 1:
			return fail(out, format, cliVersion,
				invalidArguments(fmt.Sprintf("docs destination takes at most one destination type, got %d arguments", len(args))))
		case len(args) == 1 && destType == "":
			return fail(out, format, cliVersion, &specdocs.Error{
				Code:       specdocs.CodeMissingType,
				Message:    "the destination type argument is empty",
				ValidTypes: registry.SupportedTypes(),
			})
		}

		if destType == "" {
			if given("id") || given("definition-version") {
				return fail(out, format, cliVersion, &specdocs.Error{
					Code:       specdocs.CodeMissingType,
					Message:    "--id and --definition-version need a destination type",
					ValidTypes: registry.SupportedTypes(),
				})
			}
			list, err := docs.List(specdocs.ListOptions{CLIVersion: cliVersion, Source: flagValue(cmd, "source", &source)})
			if err != nil {
				return fail(out, format, cliVersion, err)
			}
			if format == formatJSON {
				return specdocs.WriteJSON(out, list)
			}
			return specdocs.RenderDestinationListMarkdown(out, list)
		}

		doc, err := docs.Describe(specdocs.DescribeOptions{
			CLIVersion: cliVersion,
			Type:       destType,
			Version:    flagValue(cmd, "definition-version", &version),
			Source:     flagValue(cmd, "source", &source),
			ID:         flagValue(cmd, "id", &id),
		})
		if err != nil {
			return fail(out, format, cliVersion, err)
		}
		if format == formatJSON {
			return specdocs.WriteJSON(out, doc)
		}
		return specdocs.RenderDestinationMarkdown(out, doc)
	}

	cmd.Flags().StringVar(&source, "source", "", "Event stream source spec type to narrow the output to, such as javascript")
	cmd.Flags().StringVar(&id, "id", "", "Destination spec ID to name secret variables after")
	cmd.Flags().Int64Var(&version, "definition-version", 0, "Definition version to describe (default: latest verified, or latest if none verified)")
	return cmd
}

// flagValue returns value when the flag was given and nil when it was left
// out. specdocs checks every value it gets, so a flag given with its zero
// value, such as --source "$SOURCE" with SOURCE unset, fails like any other
// wrong value instead of reading as left out.
func flagValue[T any](cmd *cobra.Command, name string, value *T) *T {
	if !cmd.Flags().Changed(name) {
		return nil
	}
	return value
}
