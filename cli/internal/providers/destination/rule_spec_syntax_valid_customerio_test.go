package destination

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions"
	customerioaudience "github.com/rudderlabs/rudder-iac/cli/internal/providers/destination/definitions/customerio_audience"
	vrules "github.com/rudderlabs/rudder-iac/cli/internal/validation/rules"
)

// Version 1 of customerio_audience takes inline keys only; version 2 takes
// the account only. The spec's definition_version picks the definition.
func TestSpecSyntaxValidRuleCustomerioAudienceVersions(t *testing.T) {
	t.Parallel()

	registry := definitions.NewRegistry()
	require.NoError(t, registry.Register(customerioaudience.NewDefinition()))
	require.NoError(t, registry.Register(customerioaudience.NewDefinitionV2()))

	inline := map[string]any{
		"site_id":     "{{ .CIO_SITE_ID }}",
		"api_key":     "{{ .CIO_API_KEY }}",
		"app_api_key": "{{ .CIO_APP_API_KEY }}",
		"region":      "US",
	}
	spec := func(version int, config map[string]any) map[string]any {
		return map[string]any{
			"id":                 "cio-audience",
			"display_name":       "Customer.io Audience",
			"type":               "customerio_audience",
			"enabled":            true,
			"definition_version": version,
			"config":             config,
		}
	}
	withAccount := func(config map[string]any, value string) map[string]any {
		out := map[string]any{"rudder_account_id": value}
		for k, v := range config {
			out[k] = v
		}
		return out
	}

	for _, tc := range []struct {
		name string
		spec map[string]any
		want []vrules.ValidationResult
	}{
		{name: "version 1 with inline keys", spec: spec(1, inline)},
		{
			name: "version 1 refuses an account reference",
			spec: spec(1, withAccount(inline, "#account:cio")),
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/rudder_account_id",
				Message:   `unknown config field "rudder_account_id"`,
			}},
		},
		{
			name: "version 1 refuses a literal account id",
			spec: spec(1, withAccount(inline, "2vQyGzlGOX8Ga9XGxTiYdfVYuNL")),
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/rudder_account_id",
				Message:   `unknown config field "rudder_account_id"`,
			}},
		},
		{name: "version 2 with a reference", spec: spec(2, map[string]any{"rudder_account_id": "#account:cio"})},
		{name: "version 2 with a literal id", spec: spec(2, map[string]any{"rudder_account_id": "2vQyGzlGOX8Ga9XGxTiYdfVYuNL"})},
		{
			name: "version 2 requires the account",
			spec: spec(2, map[string]any{}),
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/rudder_account_id",
				Message:   "'rudder_account_id' is required",
			}},
		},
		{
			name: "version 2 refuses region, which the account owns",
			spec: spec(2, map[string]any{"rudder_account_id": "#account:cio", "region": "US"}),
			want: []vrules.ValidationResult{{
				Reference: "/spec/config/region",
				Message:   `unknown config field "region"`,
			}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			results := runSyntaxRule(t, registry, tc.spec)
			if tc.want == nil {
				assert.Empty(t, results)
				return
			}
			assert.Equal(t, tc.want, results)
		})
	}
}
