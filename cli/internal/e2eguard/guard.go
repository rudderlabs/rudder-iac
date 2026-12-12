// Package e2eguard decides whether the live end-to-end suite may run against
// the workspace a token belongs to.
//
// It lives apart from cli/tests so its own tests run in the unit lane: the
// suite's TestMain refuses the whole package when the verdict says no, which
// would otherwise refuse these tests too.
package e2eguard

import (
	"fmt"
	"strings"

	"github.com/rudderlabs/rudder-iac/api/client"
)

// AllowEnv must be "1" before the live suite may touch a workspace. `make
// test-e2e` sets it, and so do the CI lanes that mean to run these suites. A
// bare `go test ./...` does not, which is the point.
const AllowEnv = "RUDDER_E2E_ALLOW_DESTRUCTIVE"

// productionEnvironment is the control plane's own word for a workspace that
// must never be wiped. Asking the API beats keeping a list of workspace IDs
// current.
const productionEnvironment = "PRODUCTION"

// Verdict reports why the live suite must not run, or nil when it may.
//
// Every suite in cli/tests opens with a workspace-wide `rudder-cli destroy`,
// and the CLI falls back to the token in ~/.rudder/config.json when
// RUDDERSTACK_ACCESS_TOKEN is unset. A `go test ./...` from the repo root
// therefore deleted 398 catalog resources from the RudderStack Production
// workspace on 8 December 2026. The per-suite RUN_*_E2E gates never covered
// TestAccountsApply, TestApply or TestTransformations, and every new suite has
// to remember a gate of its own.
//
// There is no override for a production workspace. A suite that has to run
// against one is a code change under review, not an environment variable.
func Verdict(hasToken bool, workspace *client.Workspace, resolveErr error, allow string) error {
	// No credential resolves, so there is nothing to destroy. The suites that
	// need a workspace fail on their own, and the `sources listen` suites need
	// none, so this keeps their lanes running.
	if !hasToken {
		return nil
	}

	if resolveErr != nil {
		return fmt.Errorf("refusing to run: a token is configured but the workspace it belongs to could not be read, so there is no way to tell what these tests would destroy: %w", resolveErr)
	}

	if strings.EqualFold(workspace.Environment, productionEnvironment) {
		return fmt.Errorf(
			"refusing to run: these tests destroy every managed resource in the workspace they reach, and the configured token belongs to %q (%s), which the control plane reports as %s",
			workspace.Name, workspace.ID, workspace.Environment,
		)
	}

	if allow != "1" {
		return fmt.Errorf(
			"refusing to run: these tests destroy every managed resource in %q (%s). Run `make test-e2e`, or set %s=1, to say that is intended",
			workspace.Name, workspace.ID, AllowEnv,
		)
	}

	return nil
}
