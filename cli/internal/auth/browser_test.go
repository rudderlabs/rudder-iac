package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testState = "state-123"

func callback(t *testing.T, done chan callbackResult, target string) *httptest.ResponseRecorder {
	t.Helper()

	rec := httptest.NewRecorder()
	newCallbackHandler(testState, done).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, target, nil))
	return rec
}

func TestCallbackHandler(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		target     string
		wantStatus int
		want       *callbackResult
	}{
		{
			name:       "returns the code when state matches",
			target:     "/callback?code=abc&state=" + testState,
			wantStatus: http.StatusOK,
			want:       &callbackResult{code: "abc"},
		},
		{
			name:       "returns the token endpoint the backend named",
			target:     "/callback?code=abc&token_endpoint=https%3A%2F%2Fapi.eu.rudderstack.com%2FcliAuth%2Ftoken&state=" + testState,
			wantStatus: http.StatusOK,
			want:       &callbackResult{code: "abc", tokenEndpoint: "https://api.eu.rudderstack.com/cliAuth/token"},
		},
		{
			name:       "reports a refusal",
			target:     "/callback?error=access_denied&state=" + testState,
			wantStatus: http.StatusBadRequest,
			want:       &callbackResult{err: errString("authorization refused: access_denied")},
		},
		{
			name:       "reports a missing code",
			target:     "/callback?state=" + testState,
			wantStatus: http.StatusBadRequest,
			want:       &callbackResult{err: errString("callback has no authorization code")},
		},
		{
			name:       "ignores a wrong state and keeps waiting",
			target:     "/callback?code=abc&state=other",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ignores a missing state and keeps waiting",
			target:     "/callback?code=abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "ignores other paths",
			target:     "/favicon.ico",
			wantStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			done := make(chan callbackResult, 1)
			rec := callback(t, done, tt.target)

			assert.Equal(t, tt.wantStatus, rec.Code)
			if tt.want == nil {
				assert.Empty(t, done)
				return
			}

			require.Len(t, done, 1)
			got := <-done
			assert.Equal(t, tt.want.code, got.code)
			if tt.want.err == nil {
				assert.NoError(t, got.err)
				return
			}
			assert.EqualError(t, got.err, tt.want.err.Error())
		})
	}
}

func TestCallbackHandler_SecondCallbackDoesNotBlock(t *testing.T) {
	t.Parallel()

	done := make(chan callbackResult, 1)
	callback(t, done, "/callback?code=first&state="+testState)
	rec := callback(t, done, "/callback?code=second&state="+testState)

	assert.Equal(t, http.StatusOK, rec.Code)
	assert.Equal(t, callbackResult{code: "first"}, <-done)
}

func TestCallbackHandler_EscapesErrorInPage(t *testing.T) {
	t.Parallel()

	done := make(chan callbackResult, 1)
	rec := callback(t, done, "/callback?error=%3Cscript%3E&state="+testState)

	assert.NotContains(t, rec.Body.String(), "<script>")
	assert.Contains(t, rec.Body.String(), "&lt;script&gt;")
}

func TestAuthorizeURL(t *testing.T) {
	t.Parallel()

	got := authorizeURL("http://localhost:13000/", "http://127.0.0.1:5555/callback", "chal", "st", "rudder-cli on host", "hash")

	u, err := url.Parse(got)
	require.NoError(t, err)
	assert.Equal(t, "localhost:13000", u.Host)
	assert.Equal(t, "/cli-login", u.Path)
	assert.Equal(t, url.Values{
		"redirect_uri":          {"http://127.0.0.1:5555/callback"},
		"code_challenge":        {"chal"},
		"code_challenge_method": {"S256"},
		"state":                 {"st"},
		"client_name":           {"rudder-cli on host"},
		"code_confirmation":     {"hash"},
	}, u.Query())
}

func TestExchangeCode(t *testing.T) {
	t.Parallel()

	var got tokenRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, http.MethodPost, r.Method)
		assert.Equal(t, "/cliAuth/token", r.URL.Path)
		assert.Empty(t, r.Header.Get("Authorization"))
		require.NoError(t, json.NewDecoder(r.Body).Decode(&got))

		_, _ = w.Write([]byte(`{"accessToken":"pat","tokenType":"Bearer","workspaceId":"ws-1","workspaceName":"Prod","tokenName":"rudder-cli on host","expiresAt":"2027-01-02T03:04:05.000Z"}`))
	}))
	t.Cleanup(srv.Close)

	grant, err := exchangeCode(context.Background(), srv.Client(), srv.URL+"/cliAuth/token", "code", "verifier", "http://127.0.0.1:1/callback")

	require.NoError(t, err)
	assert.Equal(t, tokenRequest{
		GrantType:    "authorization_code",
		Code:         "code",
		CodeVerifier: "verifier",
		RedirectURI:  "http://127.0.0.1:1/callback",
	}, got)
	assert.Equal(t, &TokenGrant{
		AccessToken:   "pat",
		WorkspaceID:   "ws-1",
		WorkspaceName: "Prod",
		TokenName:     "rudder-cli on host",
		ExpiresAt:     "2027-01-02T03:04:05.000Z",
	}, grant)
}

func TestExchangeCode_ErrorBody(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name, status, body, want string
	}{
		{"cli-auth error", "400", `{"error":"invalid_grant"}`, "exchanging code: HTTP 400: invalid_grant"},
		{"with description", "400", `{"error":"invalid_grant","error_description":"code expired"}`, "exchanging code: HTTP 400: invalid_grant: code expired"},
		{"backend message only", "409", `{"message":"Access token limit reached"}`, "exchanging code: HTTP 409: Access token limit reached"},
		{"no JSON", "502", `bad gateway`, "exchanging code: HTTP 502"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				code, _ := strconv.Atoi(tc.status)
				w.WriteHeader(code)
				_, _ = w.Write([]byte(tc.body))
			}))
			t.Cleanup(srv.Close)

			_, err := exchangeCode(context.Background(), srv.Client(), srv.URL+"/cliAuth/token", "code", "verifier", "http://127.0.0.1:1/callback")

			assert.EqualError(t, err, tc.want)
		})
	}
}

func TestExchangeCode_EmptyToken(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(srv.Close)

	_, err := exchangeCode(context.Background(), srv.Client(), srv.URL+"/cliAuth/token", "code", "verifier", "http://127.0.0.1:1/callback")

	assert.EqualError(t, err, "token response has no access token")
}

type errString string

func (e errString) Error() string { return string(e) }

func TestResolveTokenEndpoint(t *testing.T) {
	t.Parallel()

	const api = "https://api.rudderstack.com"
	tests := []struct {
		name    string
		raw     string
		apiURL  string
		want    string
		wantErr bool
	}{
		{name: "falls back to the configured API", apiURL: api + "/", want: api + "/cliAuth/token"},
		{name: "accepts another rudderstack.com region", raw: "https://api.eu.rudderstack.com/cliAuth/token", apiURL: api, want: "https://api.eu.rudderstack.com/cliAuth/token"},
		{name: "accepts the configured host over http", raw: "http://localhost:5000/cliAuth/token", apiURL: "http://localhost:5000", want: "http://localhost:5000/cliAuth/token"},
		{name: "accepts the India region", raw: "https://api.in.rudderstack.com/cliAuth/token", apiURL: api, want: "https://api.in.rudderstack.com/cliAuth/token"},
		{name: "refuses another rudderstack.com subdomain", raw: "https://dangling.rudderstack.com/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses a staging host unless it is the configured one", raw: "https://api.staging.rudderstack.com/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses a host that only starts like rudderstack.com", raw: "https://api.rudderstack.com.evil.example/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses a host that only contains rudderstack.com", raw: "https://evilrudderstack.com/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses http on another host", raw: "http://api.eu.rudderstack.com/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses an explicit port on another host", raw: "https://api.eu.rudderstack.com:8443/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses credentials in the URL", raw: "https://user:pw@api.eu.rudderstack.com/cliAuth/token", apiURL: api, wantErr: true},
		{name: "refuses another path", raw: "https://api.eu.rudderstack.com/other", apiURL: api, wantErr: true},
		{name: "refuses a query", raw: "https://api.eu.rudderstack.com/cliAuth/token?x=1", apiURL: api, wantErr: true},
		{name: "refuses a value that is not a URL", raw: "::not a url", apiURL: api, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := resolveTokenEndpoint(tt.raw, tt.apiURL)
			if tt.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestTrustedIssuer(t *testing.T) {
	t.Parallel()

	const api = "https://api.rudderstack.com"
	tests := []struct {
		name   string
		issuer string
		apiURL string
		want   bool
	}{
		{name: "a listed regional host", issuer: "https://api.eu.rudderstack.com", apiURL: api, want: true},
		{name: "the configured host", issuer: "http://localhost:5000", apiURL: "http://localhost:5000", want: true},
		{name: "a trailing slash", issuer: "https://api.rudderstack.com/", apiURL: api, want: true},
		{name: "a subdomain that is not listed", issuer: "https://dangling.rudderstack.com", apiURL: api},
		{name: "a host written into config.json", issuer: "https://evil.example", apiURL: api},
		{name: "http on a listed host", issuer: "http://api.rudderstack.com", apiURL: api},
		{name: "a path", issuer: "https://api.rudderstack.com/x", apiURL: api},
		{name: "credentials", issuer: "https://user@api.rudderstack.com", apiURL: api},
		{name: "empty", issuer: "", apiURL: api},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, trustedIssuer(tt.issuer, tt.apiURL))
		})
	}
}

func TestExchangeCode_DoesNotFollowRedirects(t *testing.T) {
	t.Parallel()

	var hit bool
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hit = true }))
	t.Cleanup(other.Close)
	redirector := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusTemporaryRedirect)
	}))
	t.Cleanup(redirector.Close)

	_, err := exchangeCode(context.Background(), newHTTPClient(time.Second), redirector.URL+"/cliAuth/token", "code", "verifier", "http://127.0.0.1:1/callback")

	require.Error(t, err)
	assert.Contains(t, err.Error(), "HTTP 307")
	assert.False(t, hit, "the redirect target must never receive the code and verifier")
}
