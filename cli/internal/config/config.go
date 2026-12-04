package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/logger"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tidwall/pretty"
	"github.com/tidwall/sjson"
)

var (
	log = logger.New("config")
	// Below variables are set during build time using ldflags
	// and locations are defined in the Makefile. Any changes
	// to the below variables should be reflected in the Makefile
	TelemetryWriteKey     = ""
	TelemetryDataplaneURL = ""
)

const (
	AccessTokenEnvVar = "RUDDERSTACK_ACCESS_TOKEN" //nolint:gosec // an environment variable name, not a credential
	DefaultAppURL     = "https://app.rudderstack.com"

	// TokenStoreKeychain marks a browser login: the token lives in the OS
	// keychain and the config file holds none.
	TokenStoreKeychain = "keychain"
)

type Config = struct {
	Debug   bool   `mapstructure:"debug"`
	Verbose bool   `mapstructure:"verbose"`
	APIURL  string `mapstructure:"apiURL"`
	AppURL  string `mapstructure:"appURL"`
	Auth    struct {
		AccessToken   string `mapstructure:"accessToken"`
		TokenStore    string `mapstructure:"tokenStore"`
		WorkspaceID   string `mapstructure:"workspaceID"`
		WorkspaceName string `mapstructure:"workspaceName"`
		// TokenName identifies a browser login's token, so it can be revoked.
		TokenName string `mapstructure:"tokenName"`
		// TokenExpiresAt is when a browser login's token stops working, as RFC 3339 UTC.
		// Empty means the backend sent no expiry.
		TokenExpiresAt string `mapstructure:"tokenExpiresAt"`
	} `mapstructure:"auth"`
	Telemetry struct {
		Disabled     bool   `mapstructure:"disabled"`
		AnonymousID  string `mapstructure:"anonymousId"`
		WriteKey     string `mapstructure:"writeKey"`
		DataplaneURL string `mapstructure:"dataplaneURL"`
		// Notice is the version of the telemetry notice this install has
		// been shown, 0 for none.
		Notice int `mapstructure:"notice"`
	} `mapstructure:"telemetry"`
	ExperimentalFlags ExperimentalConfig `mapstructure:"flags"`
	Concurrency       struct {
		Syncer            int `mapstructure:"syncer"`
		CatalogClient     int `mapstructure:"catalogClient"`
		CompositeProvider int `mapstructure:"compositeProvider"`
		CatalogProvider   int `mapstructure:"catalogProvider"`
		DataGraph         int `mapstructure:"dataGraph"`
	}
}

func defaultConfigPath() string {
	homeDir, err := os.UserHomeDir()
	cobra.CheckErr(err)

	return fmt.Sprintf("%s/.rudder", homeDir)
}

func DefaultConfigFile() string {
	return filepath.Join(defaultConfigPath(), "config.json")
}

func InitConfig(cfgFile string) {
	log.Debug("initializing the configuration", "location", cfgFile)

	if cfgFile != "" {
		// Use config file from the flag.
	} else {
		cfgFile = DefaultConfigFile()
	}

	err := createConfigFileIfNotExists(cfgFile)
	cobra.CheckErr(err)

	viper.SetConfigFile(cfgFile)

	// set defaults
	viper.SetDefault("debug", false)
	viper.SetDefault("verbose", false)
	viper.SetDefault("apiURL", client.BASE_URL)
	viper.SetDefault("appURL", DefaultAppURL)
	viper.SetDefault("telemetry.disabled", false)
	viper.SetDefault("telemetry.writeKey", TelemetryWriteKey)
	viper.SetDefault("telemetry.dataplaneURL", TelemetryDataplaneURL)
	viper.SetDefault("concurrency.syncer", 30)
	viper.SetDefault("concurrency.catalogClient", 10)
	viper.SetDefault("concurrency.compositeProvider", 2)
	viper.SetDefault("concurrency.catalogProvider", 4)
	viper.SetDefault("concurrency.dataGraph", 4)

	viper.BindEnv("auth.accessToken", AccessTokenEnvVar)
	viper.BindEnv("apiURL", "RUDDERSTACK_API_URL")
	viper.BindEnv("appURL", "RUDDERSTACK_APP_URL")
	viper.BindEnv("telemetry.writeKey", "RUDDERSTACK_CLI_TELEMETRY_WRITE_KEY")
	viper.BindEnv("telemetry.dataplaneURL", "RUDDERSTACK_CLI_TELEMETRY_DATAPLANE_URL")
	// telemetry.disabled is not bound to an environment variable. Viper would
	// parse the value as a strict bool and fail every command on "yes", so
	// GetConfig resolves both variables with telemetryDisabled instead.
	viper.BindEnv("debug", "RUDDERSTACK_CLI_DEBUG")
	viper.BindEnv("experimental", ExperimentalEnvVar)
	viper.BindEnv("concurrency.syncer", "RUDDERSTACK_CLI_CONCURRENCY_SYNCER")
	viper.BindEnv("concurrency.catalogClient", "RUDDERSTACK_CLI_CONCURRENCY_CATALOG_CLIENT")
	viper.BindEnv("concurrency.compositeProvider", "RUDDERSTACK_CLI_CONCURRENCY_COMPOSITE_PROVIDER")
	viper.BindEnv("concurrency.catalogProvider", "RUDDERSTACK_CLI_CONCURRENCY_CATALOG_PROVIDER")

	// Automatically bind environment variables for all experimental flags
	BindExperimentalFlags()

	// load configuration
	_ = viper.ReadInConfig()
}

func createConfigFileIfNotExists(cfgFile string) error {
	configPath := filepath.Dir(cfgFile)

	info, err := os.Stat(cfgFile)
	if err == nil {
		// Older releases created the file 0644 while it held the access token,
		// and WriteFile keeps the mode of an existing file. A file the user
		// cannot chmod (read-only mount, ConfigMap) still works, so only warn.
		if info.Mode().Perm()&0o077 != 0 {
			if err := os.Chmod(cfgFile, 0o600); err != nil {
				log.Warn("could not restrict the config file to its owner", "location", cfgFile, "error", err)
			}
		}
		return nil
	}

	if os.IsNotExist(err) {
		log.Info("Config file not found, creating default configuration", "location", cfgFile)

		if err := os.MkdirAll(configPath, 0o700); err != nil {
			return fmt.Errorf("error creating config directory: %v", err)
		}
		// The logger can create the directory first with a wider mode.
		if err := os.Chmod(configPath, 0o700); err != nil {
			log.Warn("could not restrict the config directory to its owner", "location", configPath, "error", err)
		}

		file, err := os.OpenFile(cfgFile, os.O_CREATE|os.O_WRONLY, 0o600)
		if err != nil {
			return fmt.Errorf("error creating config file: %v", err)
		}
		defer file.Close()
	}

	return nil
}

// SetKeychainLogin records a browser login. The token itself goes to the
// keychain, so any token an earlier login left in the file is removed.
func SetKeychainLogin(workspaceID, workspaceName, tokenName, tokenExpiresAt string) error {
	return updateConfigE(func(data []byte) ([]byte, error) {
		return sjson.SetBytes(data, "auth", map[string]string{
			"tokenStore":     TokenStoreKeychain,
			"workspaceID":    workspaceID,
			"workspaceName":  workspaceName,
			"tokenName":      tokenName,
			"tokenExpiresAt": tokenExpiresAt,
		})
	})
}

// SetFileToken records a token login (`auth login --with-token`). It drops the
// keychain marker so the new token is the one in use.
func SetFileToken(accessToken string) error {
	// createConfigFileIfNotExists only warns when it cannot tighten the mode,
	// so refuse here rather than write a token other users can read. Windows
	// reports every writable file as 0666, so the mode says nothing there.
	if runtime.GOOS != "windows" {
		info, err := os.Stat(viper.ConfigFileUsed())
		if err != nil {
			return err
		}
		if info.Mode().Perm()&0o077 != 0 {
			return fmt.Errorf("config file %s is readable by other users (mode %o): run chmod 600 on it, then log in again", viper.ConfigFileUsed(), info.Mode().Perm())
		}
	}
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.SetBytes(data, "auth", map[string]string{"accessToken": accessToken})
	})
	return nil
}

func ClearAuth() {
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.DeleteBytes(data, "auth")
	})
}

func SetTelemetryDisabled(disabled bool) {
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.SetBytes(data, "telemetry.disabled", disabled)
	})
}

func SetTelemetryNotice(version int) {
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.SetBytes(data, "telemetry.notice", version)
	})
}

func SetTelemetryAnonymousID(anonymousID string) {
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.SetBytes(data, "telemetry.anonymousID", anonymousID)
	})
}

func SetExperimentalFlag(flagName string, enabled bool) {
	updateConfig(func(data []byte) ([]byte, error) {
		// Validate flag name exists
		if !IsValidExperimentalFlag(flagName) {
			return nil, fmt.Errorf("unknown experimental flag: %s", flagName)
		}

		return sjson.SetBytes(data, fmt.Sprintf("flags.%s", flagName), enabled)
	})
}

func ResetExperimentalFlags() {
	updateConfig(func(data []byte) ([]byte, error) {
		return sjson.DeleteBytes(data, "flags")
	})
}

func updateConfig(f func(data []byte) ([]byte, error)) {
	cobra.CheckErr(updateConfigE(f))
}

// updateConfigE is updateConfig for a caller that must clean up before it exits, such as a login
// that has already stored a token.
func updateConfigE(f func(data []byte) ([]byte, error)) error {
	configFile := viper.ConfigFileUsed()
	data, err := os.ReadFile(configFile)
	if err != nil {
		return err
	}

	newData, err := f(data)
	if err != nil {
		return err
	}

	if err := os.WriteFile(configFile, pretty.Pretty(newData), 0o600); err != nil {
		return err
	}

	_ = viper.ReadInConfig()
	return nil
}

func GetConfig() Config {
	var config Config
	err := viper.Unmarshal(&config)
	cobra.CheckErr(err)

	config.Telemetry.Disabled = telemetryDisabled(config.Telemetry.Disabled)

	if !viper.GetBool("experimental") {
		config.ExperimentalFlags = ExperimentalConfig{}
	}

	// While concurrent syncs were gated, a sub-1 concurrency.syncer was inert
	// for anyone who had not enabled the flag: WithConcurrency was never applied
	// and the syncer fell back to 1. Reading the value unconditionally would
	// fail their next apply, so clamp instead of erroring. Users who did enable
	// the flag were already refused by WithConcurrency, and clamping is the
	// quieter of the two — chosen so that no existing config breaks on upgrade.
	if config.Concurrency.Syncer < 1 {
		config.Concurrency.Syncer = 1
	}

	return config
}

func GetConfigDir() string {
	return filepath.Dir(viper.ConfigFileUsed())
}

// parseFlag reads an on/off environment value. The second result is false for
// an empty or unknown value, which callers treat as not set.
func parseFlag(value string) (on, ok bool) {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "1", "t", "true", "yes", "on":
		return true, true
	case "0", "f", "false", "no", "off":
		return false, true
	}
	return false, false
}

// telemetryDisabled applies the environment to the saved setting.
// RUDDERSTACK_CLI_TELEMETRY_DISABLED is the tool's own variable and can set
// either value, so it can re-enable telemetry for one run even over
// DO_NOT_TRACK=1. That precedence is an open design choice.
// DO_NOT_TRACK (https://donottrack.sh/) can only disable: an off value changes
// nothing, so it never overrides a saved "telemetry disable". Any other
// non-empty value, such as "y" or "2", disables, because an opt-out fails closed.
// An unknown value of the tool's own variable is ignored rather than failing the CLI.
func telemetryDisabled(saved bool) bool {
	if on, ok := parseFlag(os.Getenv("RUDDERSTACK_CLI_TELEMETRY_DISABLED")); ok {
		return on
	}

	if dnt := strings.TrimSpace(os.Getenv("DO_NOT_TRACK")); dnt != "" {
		if on, ok := parseFlag(dnt); !ok || on {
			return true
		}
	}

	return saved
}
