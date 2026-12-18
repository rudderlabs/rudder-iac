package destination

import (
	"fmt"
	"maps"
	"slices"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/accounts"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/resources"
	"github.com/rudderlabs/rudder-iac/cli/internal/secret"
)

// accountLocalKeys maps the API config keys an account of this destination
// type supplies to the destination's local keys, split as the accounts
// registry splits them. Only the registry says which account keys are secret,
// so a key moving between an account's options and secrets changes the
// destination's handling of it with no edit here.
func accountLocalKeys(registered *definitions.RegisteredDefinition) (options, secrets []string) {
	apiOptions, apiSecrets, ok := accounts.DestinationAccountKeys(registered.Type)
	if !ok {
		return nil, nil
	}
	return localKeysOf(registered, apiOptions), localKeysOf(registered, apiSecrets)
}

// localKeysOf converts API config keys to local keys through the
// definition's converter. A key the converter does not map is dropped: the
// definition cannot express it, so nothing local can refer to it.
func localKeysOf(registered *definitions.RegisteredDefinition, apiKeys []string) []string {
	local := slices.Collect(maps.Keys(apiKeyByLocalKey(registered, apiKeys)))
	slices.Sort(local)
	return local
}

// apiKeyByLocalKey maps each local key the converter gives one of apiKeys to
// that API key.
func apiKeyByLocalKey(registered *definitions.RegisteredDefinition, apiKeys []string) map[string]string {
	byLocal := map[string]string{}
	for _, apiKey := range apiKeys {
		converted, err := registered.APIToLocal(map[string]any{apiKey: apiKey})
		if err != nil {
			continue
		}
		for key, value := range converted {
			if value == apiKey {
				byLocal[key] = apiKey
			}
		}
	}
	return byLocal
}

// secretKeysFor returns the destination's secret keys for this config. A
// linked account holds its options as plain values and overrides the
// destination's copy at delivery, so a destination secret key the account
// carries as an option is a plain value while an account is linked: import
// writes it as returned, validate does not ask for a variable, and the plan
// compares it by value, so a changed value diffs and an equal one does not.
func secretKeysFor(registered *definitions.RegisteredDefinition, config map[string]any) []string {
	keys := registered.SecretKeys()
	if len(registered.AccountSuppliedKeys(config)) == 0 {
		return keys
	}
	options, _ := accountLocalKeys(registered)
	return slices.DeleteFunc(keys, func(key string) bool {
		return slices.Contains(options, key)
	})
}

// linkedAccountSecretKeys returns the keys a linked account holds as secrets,
// or nil when config links no account. The account's value overrides the
// destination's at delivery and the API never returns it, so a copy in the
// destination is never used and could never be imported.
func linkedAccountSecretKeys(registered *definitions.RegisteredDefinition, config map[string]any) []string {
	if len(registered.AccountSuppliedKeys(config)) == 0 {
		return nil
	}
	_, secrets := accountLocalKeys(registered)
	return secrets
}

// accountSecretBesideLink reports each account secret the config also sets
// beside rudder_account_id. It is validate's half of linkedAccountSecretKeys.
func accountSecretBesideLink(registered *definitions.RegisteredDefinition, config map[string]any) []definitions.ConfigError {
	var errors []definitions.ConfigError
	for _, key := range linkedAccountSecretKeys(registered, config) {
		if value, set := config[key]; !set || value == nil || value == "" {
			continue
		}
		errors = append(errors, definitions.ConfigError{
			Path: "/" + key,
			Message: fmt.Sprintf(
				"'%s' cannot be set beside '%s': the linked account holds it as a secret and overrides this value at delivery, so remove it",
				key, accountConfigKey),
		})
	}
	return errors
}

// LinkedAccountMissingKeys returns the keys a source of sourceType needs to
// connect, in the mode it connects in, that config leaves to its linked
// account spec and that the account spec holds no value for. A connection
// checks only its own mode's keys, so one account may suit device mode, cloud
// mode, Reverse ETL or any mix of them.
//
// checked is false when config links no account spec in graph, such as a
// literal remote account ID. That account's values live only in the
// workspace, so they cannot be checked locally.
func LinkedAccountMissingKeys(
	graph *resources.Graph,
	registered *definitions.RegisteredDefinition,
	sourceType string,
	config map[string]any,
) (missing []string, accountID string, checked bool) {
	ref, ok := config[accountConfigKey].(*resources.PropertyRef)
	if !ok {
		return nil, "", false
	}
	resource, exists := graph.GetResource(ref.URN)
	if !exists {
		return nil, "", false
	}
	account, ok := resource.RawData().(*accounts.AccountResource)
	if !ok {
		return nil, "", false
	}

	options, secrets, _ := accounts.DestinationAccountKeys(registered.Type)
	accountKeys := apiKeyByLocalKey(registered, append(options, secrets...))
	needed := registered.ConnectionRequiredKeys(sourceType, registered.ConnectMode(sourceType, config))
	for _, key := range needed {
		apiKey, supplied := accountKeys[key]
		if !supplied || !isEmptyValue(config[key]) {
			continue
		}
		if isEmptyValue(account.Config[apiKey]) {
			missing = append(missing, key)
		}
	}
	return missing, resource.ID(), true
}

// isEmptyValue reports whether value holds nothing, as a plain value or as a
// secret.
func isEmptyValue(value any) bool {
	switch v := value.(type) {
	case nil:
		return true
	case string:
		return v == ""
	case *secret.String:
		return v == nil || (!v.IsUnknown() && v.Reveal() == "")
	case secret.String:
		return !v.IsUnknown() && v.Reveal() == ""
	}
	return false
}
