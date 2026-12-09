package app

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/provider"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/builtin"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/common"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/table"
	"github.com/rudderlabs/rudder-iac/cli/internal/testutils"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestComposeProvidersIncludesGAProviders(t *testing.T) {
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))

	c, err := client.New("test-token")
	require.NoError(t, err)

	composite, providers, err := composeProviders(c)
	require.NoError(t, err)
	require.NotNil(t, providers.DataGraph)
	require.NotNil(t, providers.Account)
	require.NotNil(t, providers.Destination)

	cp, ok := composite.(*provider.CompositeProvider)
	require.True(t, ok)
	assert.Same(t, providers.DataGraph, cp.Providers["datagraph"])
	assert.Same(t, providers.Account, cp.Providers["account"])
	assert.Same(t, providers.Destination, cp.Providers["destination"])
	assert.Equal(t, providerOrder, cp.Order)
}

// A provider whose matchers consult another provider's matches, or whose
// specs reference its resources, must come after it in providerOrder.
func TestProviderOrderSatisfiesProviderEdges(t *testing.T) {
	t.Parallel()

	for dependent, dependencies := range providerEdges {
		for _, dependency := range dependencies {
			var (
				at     = slices.Index(providerOrder, dependent)
				before = slices.Index(providerOrder, dependency)
			)
			require.NotEqual(t, -1, at, "%s is not in providerOrder", dependent)
			require.NotEqual(t, -1, before, "%s is not in providerOrder", dependency)
			assert.Less(t, before, at, "%s must precede %s in providerOrder", dependency, dependent)
		}
	}
}

// The recording server stands in for the backend so the remote load is
// observable without credentials. Experimental mode is off: the table and
// connection kinds must register without any flag. InitConfig mutates
// process-global viper, so later tests that read config must re-init.
func TestComposeProvidersRegistersRETLTableAndConnection(t *testing.T) {
	t.Setenv("RUDDERSTACK_CLI_EXPERIMENTAL", "false")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))

	var hitConnections atomic.Bool
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/v2/retl-connections") {
			hitConnections.Store(true)
		}
		_, _ = w.Write([]byte(`{}`))
	}))
	t.Cleanup(server.Close)

	c, err := client.New("test-token", client.WithBaseURL(server.URL))
	require.NoError(t, err)

	_, providers, err := composeProviders(c)
	require.NoError(t, err)
	assert.Contains(t, providers.RETL.SupportedKinds(), connection.ResourceKind)
	assert.Contains(t, providers.RETL.SupportedKinds(), table.ResourceKind)

	_, err = providers.RETL.LoadResourcesFromRemote(t.Context())
	require.NoError(t, err)
	assert.True(t, hitConnections.Load())
}

func TestNewDestinationRegistryFlagMatrix(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name                   string
		unverifiedDestinations bool
		wantTypes              []string
		// wantHTTPVersions is the flag's effect on a type that has an
		// unverified version of its own: SupportedTypes() lists http either
		// way, so only the version list shows whether v2 registered.
		wantHTTPVersions []int64
	}{
		{
			name:                   "unverifiedDestinations disabled registers verified destinations",
			unverifiedDestinations: false,
			wantHTTPVersions:       []int64{1},
			wantTypes:              []string{"active_campaign", "adj", "adobe_analytics", "am", "attentive_tag", "bq", "bqstream", "braze", "confluent_cloud", "customerio", "facebook_conversions", "facebook_pixel", "firebase", "ga", "ga4", "gcs", "googleads", "googlepubsub", "googlesheets", "gtm", "hs", "http", "intercom", "iterable", "kafka", "kinesis", "linkedin_insight_tag", "marketo", "mp", "postgres", "posthog", "qualtrics", "redis", "rs", "s3", "s3_datalake", "salesforce", "sentry", "slack", "snowflake", "snowpipe_streaming", "statsig", "tiktok_ads", "vwo", "webhook", "zendesk"},
		},
		{
			name:                   "unverifiedDestinations enabled registers verified and unverified destinations",
			unverifiedDestinations: true,
			wantHTTPVersions:       []int64{1, 2},
			wantTypes:              []string{"active_campaign", "adj", "adobe_analytics", "am", "attentive_tag", "bingads_offline_conversions", "bq", "bqstream", "braze", "confluent_cloud", "customerio", "customerio_audience", "facebook_conversions", "facebook_pixel", "fb_custom_audience", "firebase", "ga", "ga4", "gcs", "google_adwords_offline_conversions", "google_adwords_remarketing_lists", "googleads", "googlepubsub", "googlesheets", "gtm", "hs", "http", "intercom", "iterable", "iterable_audience", "kafka", "kinesis", "linkedin_ads", "linkedin_insight_tag", "marketo", "mp", "postgres", "posthog", "qualtrics", "redis", "rs", "s3", "s3_datalake", "salesforce", "sentry", "slack", "snowflake", "snowpipe_streaming", "statsig", "tiktok_ads", "vwo", "webhook", "zendesk"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			cfg := config.Config{
				ExperimentalFlags: config.ExperimentalConfig{
					UnverifiedDestinations: tc.unverifiedDestinations,
				},
			}

			registry, err := newDestinationRegistry(cfg)
			require.NoError(t, err)
			assert.Equal(t, tc.wantTypes, registry.SupportedTypes())

			httpVersions, err := registry.Versions("http")
			require.NoError(t, err)
			assert.Equal(t, tc.wantHTTPVersions, httpVersions)
			assert.True(t, builtin.IsVerified("http", 1))
			assert.False(t, builtin.IsVerified("http", 2))
		})
	}
}

// Every definition that models connection_mode must also convert it. A config
// field without the matching converter properties passes validation but drops
// the key from the API payload, erasing whatever the user set upstream on the
// first apply — so assert the mapping fleet-wide rather than per definition.
func TestDestinationConnectionModeIsConverted(t *testing.T) {
	t.Parallel()

	cfg := config.Config{
		ExperimentalFlags: config.ExperimentalConfig{
			UnverifiedDestinations: true,
		},
	}

	registry, err := newDestinationRegistry(cfg)
	require.NoError(t, err)

	apiSourceTypes := common.LocalToAPISourceTypes()

	for _, destType := range registry.SupportedTypes() {
		versions, err := registry.Versions(destType)
		require.NoError(t, err)

		for _, version := range versions {
			def, err := registry.Get(destType, version)
			require.NoError(t, err)

			if !modelsConnectionMode(def) {
				continue
			}

			for _, sourceType := range def.SupportedSourceTypes() {
				modes, err := def.ConnectionModes(sourceType)
				require.NoError(t, err)
				require.NotEmpty(t, modes, "%s: no connection modes for %s", destType, sourceType)

				api, err := def.LocalToAPI(map[string]any{
					"connection_mode": map[string]any{sourceType: modes[0]},
				})
				require.NoError(t, err)

				assert.Equal(t,
					map[string]any{apiSourceTypes[sourceType]: modes[0]},
					api["connectionMode"],
					"%s: connection_mode.%s is not converted", destType, sourceType,
				)
			}
		}
	}
}

// modelsConnectionMode reports whether the definition's config struct declares
// the key, distinguished by the closed allowlist rejecting it when it does not.
func modelsConnectionMode(def *definitions.RegisteredDefinition) bool {
	for _, err := range def.ValidateConfig(map[string]any{"connection_mode": map[string]any{}}) {
		if err.Path == "/connection_mode" && strings.Contains(err.Message, "unknown config field") {
			return false
		}
	}
	return true
}

type workspaceHTTPClientFunc func(*http.Request) (*http.Response, error)

func (f workspaceHTTPClientFunc) Do(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestNewDepsDiscoversEUWorkspaceBeforeProviderRequest(t *testing.T) {
	t.Setenv("RUDDERSTACK_API_URL", "")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))

	var workspaceRequests atomic.Int32
	var providerRequests atomic.Int32
	httpClient := workspaceHTTPClientFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Path == "/v2/workspace" {
			workspaceRequests.Add(1)
			assert.Equal(t, "api.rudderstack.com", r.URL.Host)
			return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"workspace":{"id":"ws-eu","region":"EU"}}`))}, nil
		}
		providerRequests.Add(1)
		assert.Equal(t, "api.eu.rudderstack.com", r.URL.Host)
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`))}, nil
	})

	d, err := newDeps("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)
	assert.EqualValues(t, 0, workspaceRequests.Load()) // Construction stays request-free.

	// A call through the composed provider, not the client, so a provider built
	// on a different client would route to the US host and fail here.
	_, err = d.Providers().RETL.LoadResourcesFromRemote(t.Context())
	require.NoError(t, err)
	assert.Positive(t, providerRequests.Load())
	assert.Equal(t, client.BASE_URL_EU, d.Client().URL(""))

	workspace, err := d.Client().Workspaces.GetByAuthToken(t.Context())
	require.NoError(t, err)
	assert.Equal(t, &client.Workspace{ID: "ws-eu", Region: "EU"}, workspace)
	assert.EqualValues(t, 1, workspaceRequests.Load())
}

func TestNewDepsKeepsExplicitAPIURL(t *testing.T) {
	t.Setenv("RUDDERSTACK_API_URL", "")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	const apiURL = "https://api.custom.test"
	testutils.SetConfig(t, "apiURL", apiURL)

	var requests atomic.Int32
	httpClient := workspaceHTTPClientFunc(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		assert.Equal(t, apiURL+"/v2/workspace", r.URL.String())
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"workspace":{"id":"ws-eu","region":"EU"}}`))}, nil
	})

	d, err := newDeps("test-token", client.WithHTTPClient(httpClient))
	require.NoError(t, err)
	assert.EqualValues(t, 0, requests.Load())

	workspace, err := d.Client().Workspaces.GetByAuthToken(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "EU", workspace.Region)
	assert.Equal(t, apiURL, d.Client().URL(""))
}

func TestNewOfflineDepsSendsNoRequest(t *testing.T) {
	t.Setenv("RUDDERSTACK_API_URL", "")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))
	var requests atomic.Int32
	httpClient := workspaceHTTPClientFunc(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		return nil, fmt.Errorf("unexpected request")
	})

	// Offline deps differ from online deps only by the placeholder token, so
	// this seam covers the path NewOfflineDeps takes.
	_, err := newDeps("offline", client.WithHTTPClient(httpClient))
	require.NoError(t, err)
	assert.EqualValues(t, 0, requests.Load())
}

func TestNewOfflineDepsNeedsNoToken(t *testing.T) {
	t.Setenv("RUDDERSTACK_ACCESS_TOKEN", "")
	config.InitConfig(filepath.Join(t.TempDir(), "config.json"))

	_, err := NewDeps()
	require.ErrorContains(t, err, "access token is required")

	_, err = NewOfflineDeps()
	require.NoError(t, err)
}

// The sentinel is joined out of band so the exit-code classifier can match it
// without the message carrying a "not authenticated: " prefix. Collapse the
// wrapper into a "%w: " prefix and the second assertion fails.
func TestNotAuthenticatedTagsWithoutChangingTheMessage(t *testing.T) {
	err := notAuthenticated("access token is required, please run `%s`", "rudder-cli auth login")

	assert.True(t, errors.Is(err, ErrNotAuthenticated), "the classifier matches on this sentinel")
	assert.Equal(t, "access token is required, please run `rudder-cli auth login`", err.Error())
}
