package config

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/spf13/viper"
)

// ExperimentalEnvVar turns experimental mode on. Without it every experimental
// flag reads as false, whatever its own variable says.
const ExperimentalEnvVar = "RUDDERSTACK_CLI_EXPERIMENTAL"

// ExperimentalConfig defines all available experimental flags
// All flags default to false for safety - explicit opt-in required
type ExperimentalConfig struct {
	// EventRuleIncludes enables including event rules from other tracking plans
	EventRuleIncludes bool `mapstructure:"eventRuleIncludes"`
	// ImportMerge enables import-manifest.yaml generation during `import workspace`
	// and treats the import-manifest kind as a recognized spec kind during
	// validation. This feature `import workspace --merge` links matching
	// remote resources to existing local project resources instead of
	// generating duplicate specs
	ImportMerge bool `mapstructure:"importMerge"`
	// ImportManaged enables `import workspace --managed`, which writes the
	// resources the CLI already manages in a workspace as specs.
	ImportManaged bool `mapstructure:"importManaged"`
	// UnverifiedDestinations enables registration of destination definitions
	// that still need the unverified gate.
	UnverifiedDestinations bool `mapstructure:"unverifiedDestinations"`
	// SourcesListen shows and enables the `sources` command group: a local listener that
	// captures the events an app sends, and the commands that read them.
	SourcesListen bool `mapstructure:"sourcesListen"`
	// OAuthAccounts enables `workspace accounts create` and
	// `workspace accounts reauthorize`, which authorize an OAuth integration
	// account in a browser. They call a control-plane handoff API that is not
	// released yet (docs/oauth-account-handoff.md), so they cannot work against
	// production and must stay opt-in until it ships.
	OAuthAccounts bool `mapstructure:"oauthAccounts"`
	// BrowserLogin makes `auth login` sign in through the browser and store the
	// token in the OS keychain. It calls the config-backend /cliAuth endpoints and
	// the web app /cli-login page, which are not released yet, so it stays opt-in.
	BrowserLogin bool `mapstructure:"browserLogin"`
}

// getAvailableExperimentalFlags returns information about all available experimental flags
func getAvailableExperimentalFlags() []string {
	cfg := GetConfig()
	experimental := cfg.ExperimentalFlags
	expType := reflect.TypeOf(experimental)

	var flags []string
	for i := 0; i < expType.NumField(); i++ {
		field := expType.Field(i)

		// Get the mapstructure tag as the flag name
		flagName := field.Tag.Get("mapstructure")
		if flagName != "" {
			flags = append(flags, flagName)
		}
	}

	return flags
}

// IsValidExperimentalFlag checks if a flag name is valid
func IsValidExperimentalFlag(flagName string) bool {
	flags := getAvailableExperimentalFlags()
	for _, flag := range flags {
		if flag == flagName {
			return true
		}
	}
	return false
}

// GetEnvironmentVariableName returns the environment variable name for a given experimental flag
func GetEnvironmentVariableName(flagName string) string {
	matchFirstCap := regexp.MustCompile("(.)([A-Z][a-z]+)")
	matchAllCap := regexp.MustCompile("([a-z0-9])([A-Z])")

	snake := matchFirstCap.ReplaceAllString(flagName, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")

	return fmt.Sprintf("RUDDERSTACK_X_%s", strings.ToUpper(snake))
}

// BindExperimentalFlags automatically binds environment variables for all experimental flags
func BindExperimentalFlags() {
	flags := getAvailableExperimentalFlags()

	for _, flag := range flags {
		// Set default value to false (all experimental flags are disabled by default)
		viperKey := fmt.Sprintf("flags.%s", flag)
		viper.SetDefault(viperKey, false)

		// Generate environment variable name
		envVarName := GetEnvironmentVariableName(flag)

		// Bind environment variable
		viper.BindEnv(viperKey, envVarName)
	}
}
