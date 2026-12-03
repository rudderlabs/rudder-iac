package auth

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// TokenGrant is the config-backend reply to a code exchange.
type TokenGrant struct {
	AccessToken   string `json:"accessToken"`
	WorkspaceID   string `json:"workspaceId"`
	WorkspaceName string `json:"workspaceName"`
	TokenName     string `json:"tokenName"`
	// ExpiresAt is when the token stops working, RFC 3339. Empty when the backend sends none.
	ExpiresAt string `json:"expiresAt"`
	// Issuer is the base URL of the backend that redeemed the code, where the
	// token is revoked later. The CLI sets it, the backend does not send it.
	Issuer string `json:"-"`
}

type BrowserLoginOptions struct {
	AppURL     string
	APIURL     string
	ClientName string
	NoBrowser  bool
	Timeout    time.Duration
	// Progress gets the URL and status lines. It is stderr in the CLI, so an
	// agent that parses stdout as JSON still sees the URL.
	Progress    io.Writer
	OpenBrowser func(string) error
	HTTPClient  *http.Client
}

type callbackResult struct {
	code          string
	tokenEndpoint string
	err           error
}

// BrowserLogin runs the authorization code + PKCE flow over a loopback
// redirect (RFC 7636, RFC 8252) and returns the workspace token.
func BrowserLogin(ctx context.Context, opts BrowserLoginOptions) (*TokenGrant, error) {
	verifier, err := newCodeVerifier()
	if err != nil {
		return nil, fmt.Errorf("generating code verifier: %w", err)
	}
	confirmation, err := newConfirmationCode()
	if err != nil {
		return nil, err
	}
	state, err := newState()
	if err != nil {
		return nil, fmt.Errorf("generating state: %w", err)
	}

	// RFC 8252: listen on loopback only, never on all interfaces.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("starting callback listener: %w", err)
	}
	redirectURI := fmt.Sprintf("http://%s/callback", ln.Addr())

	done := make(chan callbackResult, 1)
	srv := &http.Server{
		Handler:           newCallbackHandler(state, done),
		ReadHeaderTimeout: 5 * time.Second,
		// A local client that withholds a request body must not keep the login waiting.
		ReadTimeout: 10 * time.Second,
	}
	go func() { _ = srv.Serve(ln) }()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			_ = srv.Close()
		}
	}()

	loginURL := authorizeURL(opts.AppURL, redirectURI, codeChallengeS256(verifier), state, opts.ClientName, confirmationHash(confirmation))
	fmt.Fprintf(opts.Progress, "Confirmation code: %s\nThe sign-in page asks for it. Approve only a sign-in you started here.\n\n", confirmation)
	fmt.Fprintf(opts.Progress, "Open this URL to sign in and pick a workspace:\n\n  %s\n\n", loginURL)
	if !opts.NoBrowser {
		if err := opts.OpenBrowser(loginURL); err != nil {
			fmt.Fprintln(opts.Progress, "Could not open a browser. Open the URL above yourself.")
		} else {
			fmt.Fprintln(opts.Progress, "Opened your browser. Waiting for you to authorize...")
		}
	}

	ctx, cancel := context.WithTimeout(ctx, opts.Timeout)
	defer cancel()

	var res callbackResult
	select {
	case res = <-done:
	case <-ctx.Done():
		return nil, fmt.Errorf("no sign-in within %s (%w). Run `rudder-cli auth login --no-browser` to print the URL, or pipe a token into `rudder-cli auth login --with-token`", opts.Timeout, ctx.Err())
	}
	if res.err != nil {
		return nil, res.err
	}

	endpoint, err := resolveTokenEndpoint(res.tokenEndpoint, opts.APIURL)
	if err != nil {
		return nil, err
	}
	grant, err := exchangeCode(ctx, opts.HTTPClient, endpoint, res.code, verifier, redirectURI)
	if err != nil {
		return nil, err
	}
	u, _ := url.Parse(endpoint)
	grant.Issuer = u.Scheme + "://" + u.Host
	return grant, nil
}

// trustedHosts are the regional API hosts the CLI sends a code and a token to besides the one in its
// own config. A new region needs a CLI release, which is the price of not trusting every subdomain.
var trustedHosts = map[string]bool{
	"api.rudderstack.com":    true,
	"api.eu.rudderstack.com": true,
	"api.in.rudderstack.com": true,
}

// trustedOrigin reports whether the CLI may send a code or a token to u: the API host in its own
// config, or a listed regional host over HTTPS on the default port.
func trustedOrigin(u *url.URL, apiURL string) bool {
	if api, err := url.Parse(apiURL); err == nil && u.Scheme == api.Scheme && u.Host == api.Host {
		return true
	}
	return u.Scheme == "https" && u.Port() == "" && trustedHosts[strings.ToLower(u.Hostname())]
}

// trustedIssuer is trustedOrigin for a stored issuer, which is a bare scheme and host.
func trustedIssuer(issuer, apiURL string) bool {
	u, err := url.Parse(issuer)
	if err != nil || u.User != nil || (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	return trustedOrigin(u, apiURL)
}

// resolveTokenEndpoint picks where to redeem the code. The backend that issued it names its own
// endpoint, because an approval in one region cannot be redeemed in another. The callback is
// reachable by other local processes, so the CLI sends the code and verifier only to a trusted
// origin and aborts otherwise.
func resolveTokenEndpoint(raw, apiURL string) (string, error) {
	const tokenPath = "/cliAuth/token" //nolint:gosec // a URL path, not a credential
	if raw == "" {
		return strings.TrimSuffix(apiURL, "/") + tokenPath, nil
	}

	u, err := url.Parse(raw)
	if err != nil || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Path != tokenPath {
		return "", fmt.Errorf("refusing token endpoint %q: not a %s URL", raw, tokenPath)
	}
	if !trustedOrigin(u, apiURL) {
		return "", fmt.Errorf("refusing token endpoint %q: not the configured API host or a RudderStack regional API host", raw)
	}
	return u.String(), nil
}

func authorizeURL(appURL, redirectURI, challenge, state, clientName, confirmation string) string {
	q := url.Values{
		"redirect_uri":          {redirectURI},
		"code_challenge":        {challenge},
		"code_challenge_method": {"S256"},
		"state":                 {state},
		"client_name":           {clientName},
		"code_confirmation":     {confirmation},
	}
	return strings.TrimSuffix(appURL, "/") + "/cli-login?" + q.Encode()
}

// newCallbackHandler serves the loopback redirect. It reports the first
// callback that carries the right state; a callback with a wrong state is
// refused and does not end the wait, so a stray request cannot abort a login.
func newCallbackHandler(state string, done chan<- callbackResult) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/callback" {
			http.NotFound(w, r)
			return
		}

		q := r.URL.Query()
		if subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			writePage(w, http.StatusBadRequest, "Sign-in failed", "The sign-in request does not match this terminal. Run rudder-cli auth login again.")
			return
		}

		var res callbackResult
		switch {
		case q.Get("error") != "":
			res.err = fmt.Errorf("authorization refused: %s", q.Get("error"))
		case q.Get("code") == "":
			res.err = errors.New("callback has no authorization code")
		default:
			res.code = q.Get("code")
			res.tokenEndpoint = q.Get("token_endpoint")
		}

		if res.err != nil {
			writePage(w, http.StatusBadRequest, "Sign-in failed", res.err.Error()+". Return to the terminal.")
		} else {
			writePage(w, http.StatusOK, "Authorization received", "Return to your terminal to finish signing in. You can close this tab.")
		}

		select {
		case done <- res:
		default:
		}
	})
}

type tokenRequest struct {
	GrantType    string `json:"grantType"`
	Code         string `json:"code"`
	CodeVerifier string `json:"codeVerifier"`
	RedirectURI  string `json:"redirectUri"`
}

func exchangeCode(ctx context.Context, httpClient *http.Client, endpoint, code, verifier, redirectURI string) (*TokenGrant, error) {
	body, err := json.Marshal(tokenRequest{
		GrantType:    "authorization_code",
		Code:         code,
		CodeVerifier: verifier,
		RedirectURI:  redirectURI,
	})
	if err != nil {
		return nil, fmt.Errorf("encoding token request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("building token request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	res, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("exchanging code: %w", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("reading token response: %w", err)
	}

	if res.StatusCode != http.StatusOK {
		// cli-auth errors carry error and error_description; other backend errors
		// (quota, duplicate name, role) carry only message.
		var e struct {
			Error       string `json:"error"`
			Description string `json:"error_description"`
			Message     string `json:"message"`
		}
		_ = json.Unmarshal(data, &e)
		var parts []string
		for _, p := range []string{e.Error, e.Description, e.Message} {
			if p = strings.TrimSpace(p); p != "" {
				parts = append(parts, p)
			}
		}
		if len(parts) == 0 {
			return nil, fmt.Errorf("exchanging code: HTTP %d", res.StatusCode)
		}
		return nil, fmt.Errorf("exchanging code: HTTP %d: %s", res.StatusCode, strings.Join(parts, ": "))
	}

	grant := &TokenGrant{}
	if err := json.Unmarshal(data, grant); err != nil {
		return nil, fmt.Errorf("decoding token response: %w", err)
	}
	if grant.AccessToken == "" {
		return nil, errors.New("token response has no access token")
	}
	return grant, nil
}

func writePage(w http.ResponseWriter, status int, title, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	title, message = html.EscapeString(title), html.EscapeString(message)
	fmt.Fprintf(w, `<!doctype html><html><head><meta charset="utf-8"><title>%s</title>
<style>body{font-family:-apple-system,Segoe UI,sans-serif;background:#f4f2ee;display:grid;place-items:center;min-height:100vh;margin:0}
.card{background:#fff;border-radius:14px;box-shadow:0 8px 30px #0001;padding:32px 36px;max-width:420px}h1{font-size:20px;margin:0 0 8px}p{color:#6b665e}</style>
</head><body><div class="card"><h1>%s</h1><p>%s</p></div></body></html>`, title, title, message)
}
