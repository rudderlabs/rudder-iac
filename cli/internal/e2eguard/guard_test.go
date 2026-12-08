package e2eguard

import (
	"errors"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerdict(t *testing.T) {
	var (
		production = &client.Workspace{ID: "ws-prod", Name: "RudderStack Production", Environment: "PRODUCTION"}
		disposable = &client.Workspace{ID: "ws-e2e", Name: "cli-e2e", Environment: "DEVELOPMENT"}
		unlabelled = &client.Workspace{ID: "ws-unknown", Name: "some workspace"}
	)

	for _, tc := range []struct {
		name      string
		hasToken  bool
		workspace *client.Workspace
		resolve   error
		allow     string
		refused   string
	}{
		{
			name:    "no token resolves, so nothing can be destroyed",
			allow:   "",
			refused: "",
		},
		{
			name:      "a production workspace is refused even with the opt-in",
			hasToken:  true,
			workspace: production,
			allow:     "1",
			refused:   "RudderStack Production",
		},
		{
			name:      "a disposable workspace still needs the opt-in",
			hasToken:  true,
			workspace: disposable,
			allow:     "",
			refused:   "RUDDER_E2E_ALLOW_DESTRUCTIVE=1",
		},
		{
			name:      "a disposable workspace with the opt-in runs",
			hasToken:  true,
			workspace: disposable,
			allow:     "1",
			refused:   "",
		},
		{
			name:      "an unlabelled workspace runs only with the opt-in",
			hasToken:  true,
			workspace: unlabelled,
			allow:     "1",
			refused:   "",
		},
		{
			name:     "a token whose workspace cannot be read is refused",
			hasToken: true,
			resolve:  errors.New("401 unauthorized"),
			allow:    "1",
			refused:  "401 unauthorized",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := Verdict(tc.hasToken, tc.workspace, tc.resolve, tc.allow)

			if tc.refused == "" {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.refused)
		})
	}
}

// The opt-in is a deliberate act, so only the exact value counts. A stray
// "true" or "0" must not read as consent.
func TestVerdictOnlyAcceptsOne(t *testing.T) {
	disposable := &client.Workspace{ID: "ws-e2e", Name: "cli-e2e", Environment: "DEVELOPMENT"}

	for _, allow := range []string{"", "0", "true", "yes", "2"} {
		assert.Error(t, Verdict(true, disposable, nil, allow), "allow=%q must not permit the run", allow)
	}
	assert.NoError(t, Verdict(true, disposable, nil, "1"))
}
