package auth

import (
	"fmt"
	"time"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

// expiryWarningWindow is how long before a token expires that commands start to say so.
const expiryWarningWindow = 7 * 24 * time.Hour

// normalizeExpiry returns raw as RFC 3339 UTC, or "" when raw is empty or not a time. A backend
// that sends no expiry, or one the CLI cannot read, leaves the login without a recorded expiry.
func normalizeExpiry(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// ExpiryWarning returns a message when the stored browser login token has expired or expires
// within a week, and "" otherwise. A token from the environment or the config file is not the
// CLI's to warn about, so it returns "" when envToken is set or the login is not in the keychain.
func ExpiryWarning(cfg config.Config, now time.Time, envToken bool) string {
	if envToken || cfg.Auth.TokenStore != config.TokenStoreKeychain || cfg.Auth.TokenExpiresAt == "" {
		return ""
	}
	expires, err := time.Parse(time.RFC3339, cfg.Auth.TokenExpiresAt)
	if err != nil {
		return ""
	}
	date := expires.UTC().Format("2 Jan 2006")
	switch remaining := expires.Sub(now); {
	case remaining <= 0:
		return fmt.Sprintf("The stored access token expired on %s. Run `rudder-cli auth login` to sign in again.", date)
	case remaining <= expiryWarningWindow:
		return fmt.Sprintf("The stored access token expires on %s. Run `rudder-cli auth login` to renew it.", date)
	}
	return ""
}
