package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/rudderlabs/rudder-iac/cli/internal/config"
)

// newHTTPClient returns the client for the code exchange and the revoke. It refuses redirects: a 307
// or 308 would send the code and verifier, or the PAT, to whatever host the response names.
func newHTTPClient(timeout time.Duration) *http.Client {
	return &http.Client{
		Timeout:       timeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

// storedLogin is a browser login's token and what it takes to revoke it.
type storedLogin struct {
	token       string
	name        string
	workspaceID string
	issuer      string
}

// loadStoredLogin returns the browser login in the keychain, or nil when there
// is none the CLI can revoke.
func loadStoredLogin(cfg config.Config) *storedLogin {
	a := cfg.Auth
	if a.TokenStore != config.TokenStoreKeychain || a.TokenName == "" || a.TokenIssuer == "" || a.WorkspaceID == "" {
		return nil
	}
	// config.json is writable by any process of this user, so a changed issuer must not receive the PAT.
	if !trustedIssuer(a.TokenIssuer, cfg.APIURL) {
		return nil
	}
	token, err := NewKeychain().Get(KeychainAccount(cfg.APIURL))
	if err != nil || token == "" {
		return nil
	}
	return &storedLogin{token: token, name: a.TokenName, workspaceID: a.WorkspaceID, issuer: a.TokenIssuer}
}

// revokeToken deletes a personal access token by name, with the token itself as
// the credential. The issuing region's backend holds it, so issuer is the host
// that redeemed the code.
func revokeToken(ctx context.Context, httpClient *http.Client, issuer, workspaceID, name, token string) error {
	endpoint := fmt.Sprintf("%s/workspaces/%s/accessTokens?name=%s", issuer, url.PathEscape(workspaceID), url.QueryEscape(name))
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, endpoint, nil)
	if err != nil {
		return fmt.Errorf("building revoke request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)

	res, err := httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("revoking token: %w", err)
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("revoking token: HTTP %d", res.StatusCode)
	}
	return nil
}

// revokeBestEffort revokes a token and warns instead of failing. A login or
// logout must not break because the network is down or the token is already gone.
func revokeBestEffort(ctx context.Context, httpClient *http.Client, stderr io.Writer, issuer, workspaceID, name, token string) bool {
	err := revokeToken(ctx, httpClient, issuer, workspaceID, name, token)
	if err == nil {
		return true
	}
	if !errors.Is(err, context.Canceled) {
		fmt.Fprintf(stderr, "Could not revoke token %q (%v). Delete it in the RudderStack app.\n", name, err)
	}
	return false
}
