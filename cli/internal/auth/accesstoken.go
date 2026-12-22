package auth

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/oauthhandoff"
	"github.com/rudderlabs/rudder-iac/cli/internal/ui"
	"golang.org/x/term"
)

type LoginOptions struct {
	NoBrowser  bool
	JSONOutput bool
	UserAgent  string
	Stdout     io.Writer
	Stderr     io.Writer
	// SessionID is sent in client.SessionIDHeader on the workspace lookup.
	// Empty sends no header.
	SessionID string
}

// Login signs in through the browser, stores the token in the keychain and
// prints the workspace the token belongs to.
func Login(ctx context.Context, opts LoginOptions) error {
	var (
		cfg        = config.GetConfig()
		httpClient = newHTTPClient(30 * time.Second)
	)

	// Read the previous login before the new token replaces it in the keychain.
	previous := loadStoredLogin(cfg)

	grant, err := BrowserLogin(ctx, BrowserLoginOptions{
		AppURL:      cfg.AppURL,
		APIURL:      cfg.APIURL,
		ClientName:  clientName(),
		NoBrowser:   opts.NoBrowser || !oauthhandoff.CanOpenBrowser(),
		Timeout:     5 * time.Minute,
		Progress:    opts.Stderr,
		OpenBrowser: oauthhandoff.OpenBrowser,
		HTTPClient:  httpClient,
	})
	if err != nil {
		return err
	}

	record := func(g *TokenGrant) error {
		return config.SetKeychainLogin(g.WorkspaceID, g.WorkspaceName, g.TokenName, normalizeExpiry(g.ExpiresAt))
	}
	if err := saveLogin(NewKeychain(), KeychainAccount(cfg.APIURL), grant, previous, record); err != nil {
		// Nothing holds the new token, so revoke it rather than leave it live.
		revokeBestEffort(ctx, httpClient, opts.Stderr, cfg.APIURL, grant.WorkspaceID, grant.TokenName, grant.AccessToken)
		return err
	}
	// Only now, with the new token stored, revoke the one it replaced.
	if previous != nil && previous.name != grant.TokenName {
		revokeBestEffort(ctx, httpClient, opts.Stderr, cfg.APIURL, previous.workspaceID, previous.name, previous.token)
	}

	c, err := client.New(grant.AccessToken, client.WithBaseURL(cfg.APIURL), client.WithUserAgent(opts.UserAgent), client.WithSessionID(opts.SessionID))
	if err != nil {
		return fmt.Errorf("creating API client: %w", err)
	}
	workspace, err := c.Workspaces.GetByAuthToken(ctx)
	if err != nil {
		return fmt.Errorf("fetching workspace information: %w", err)
	}

	expiresAt := normalizeExpiry(grant.ExpiresAt)
	if opts.JSONOutput {
		out := map[string]string{
			"status":        "authenticated",
			"workspaceID":   workspace.ID,
			"workspaceName": workspace.Name,
			"tokenName":     grant.TokenName,
			"tokenStore":    config.TokenStoreKeychain,
		}
		if expiresAt != "" {
			out["expiresAt"] = expiresAt
		}
		return json.NewEncoder(opts.Stdout).Encode(out)
	}
	_, err = fmt.Fprintf(opts.Stdout, "Signed in to workspace %q (%s). The token is in the OS keychain%s.\n", workspace.Name, workspace.ID, expiryClause(expiresAt))
	return err
}

// saveLogin stores the new token in the keychain and records it in the config. When the config
// write fails it puts the keychain back as it was, so the previous login still works and the caller
// can revoke the new token.
func saveLogin(store TokenStore, account string, grant *TokenGrant, previous *storedLogin, record func(*TokenGrant) error) error {
	if err := store.Set(account, grant.AccessToken); err != nil {
		return fmt.Errorf("storing token in keychain (use `rudder-cli auth login --with-token` where no keychain exists): %w", err)
	}
	if err := record(grant); err != nil {
		if previous != nil {
			_ = store.Set(account, previous.token)
		} else {
			_ = store.Delete(account)
		}
		return fmt.Errorf("recording the login in the config file: %w", err)
	}
	return nil
}

// expiryClause is the end of the sign-in message: " and expires on 2 Jan 2027", or nothing.
func expiryClause(expiresAt string) string {
	t, err := time.Parse(time.RFC3339, expiresAt)
	if err != nil {
		return ""
	}
	return " and expires on " + t.UTC().Format("2 Jan 2006")
}

// clientName names the token after this machine. RUDDERSTACK_CLI_DEVICE_NAME
// overrides the hostname, for shared or generically named machines.
func clientName() string {
	if name := strings.TrimSpace(os.Getenv("RUDDERSTACK_CLI_DEVICE_NAME")); name != "" {
		return "rudder-cli on " + name
	}
	host, err := os.Hostname()
	if err != nil || host == "" {
		return "rudder-cli"
	}
	return "rudder-cli on " + host
}

// LoginWithToken stores a token in the config file, for CI and hosts without
// a keychain. On a terminal it prompts without echo; otherwise it reads the
// first line of stdin.
func LoginWithToken(stdin *os.File) error {
	var (
		accessToken string
		err         error
	)
	if term.IsTerminal(int(stdin.Fd())) {
		accessToken, err = ui.AskSecret("Enter your access token:")
	} else {
		accessToken, err = readTokenLine(stdin)
	}
	if err != nil {
		return fmt.Errorf("reading access token: %w", err)
	}
	if accessToken == "" {
		return errors.New("access token is empty")
	}

	// Write the file first: when the write is refused, the keychain login stays.
	// A keychain token outranks the file, so drop it once the file holds the new one.
	cfg := config.GetConfig()
	if err := config.SetFileToken(accessToken); err != nil {
		return err
	}
	return removeKeychainToken(cfg)
}

func readTokenLine(r io.Reader) (string, error) {
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil && !errors.Is(err, io.EOF) {
		return "", err
	}
	return strings.TrimSpace(line), nil
}

// Logout removes the keychain token and every auth key from the config file.
// A RUDDERSTACK_ACCESS_TOKEN in the environment stays in effect.
func Logout(stderr io.Writer) error {
	cfg := config.GetConfig()
	revoked := false
	if stored := loadStoredLogin(cfg); stored != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		revoked = revokeBestEffort(ctx, newHTTPClient(15*time.Second), stderr, cfg.APIURL, stored.workspaceID, stored.name, stored.token)
	}

	// Keep the marker when the delete fails, so a later logout looks again.
	if err := removeKeychainToken(cfg); err != nil {
		return err
	}
	config.ClearAuth()

	if revoked {
		fmt.Fprintln(stderr, "Signed out and revoked the token.")
	} else {
		fmt.Fprintln(stderr, "Signed out. The token stays valid until you revoke it in the RudderStack app.")
	}
	if os.Getenv(config.AccessTokenEnvVar) != "" {
		fmt.Fprintf(stderr, "%s is still set in your environment.\n", config.AccessTokenEnvVar)
	}
	return nil
}

// removeKeychainToken skips the keychain unless a browser login put a token
// there, so CI runners with no Secret Service never touch it.
func removeKeychainToken(cfg config.Config) error {
	if cfg.Auth.TokenStore != config.TokenStoreKeychain {
		return nil
	}
	err := NewKeychain().Delete(KeychainAccount(cfg.APIURL))
	if err != nil && !errors.Is(err, ErrTokenNotFound) {
		return fmt.Errorf("removing token from keychain: %w", err)
	}
	return nil
}
