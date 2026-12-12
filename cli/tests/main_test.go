package tests

import (
	"context"
	"fmt"
	"os"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/auth"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/internal/e2eguard"
)

var (
	cliBinPath string
)

// TestMain builds the rudder-cli binary once, exposes it via PATH and then
// runs the package tests. It honours the cli/logging and cli/testing rules by
// printing only essential information and performing cleanup after execution.
func TestMain(m *testing.M) {
	// First, before the sweeps below: they delete upstream resources too.
	requireDisposableWorkspace()

	// A cancelled run can leave its connection seed behind, and the suites that
	// run before TestRETLConnectionImportClaim cannot destroy past it.
	if os.Getenv("RUN_RETL_E2E") == "1" {
		sweepSeededConnections()
	}
	sweepLeftoverUnmanagedWebhooks()

	exec, err := NewCmdExecutor("")
	if err != nil {
		fmt.Println("failed to init executor:", err)
		os.Exit(1)
	}

	bin, err := NewCLIBinary(exec)
	if err != nil {
		fmt.Println("failed to init cli binary:", err)
		os.Exit(1)
	}

	path, err := bin.Setup()
	if err != nil {
		fmt.Println("failed to setup cli binary:", err)
		os.Exit(1)
	}

	cliBinPath = path // Set global cli binary path
	exitCode := m.Run()

	if err := bin.Clean(); err != nil {
		fmt.Println("failed to clean cli binary: ", err)
		os.Exit(1)
	}

	os.Exit(exitCode)
}

// requireDisposableWorkspace exits before any test or sweep runs when the
// configured token belongs to a workspace this suite must not wipe.
// e2eguard.Verdict holds the rules and the reason the gate is here rather than
// in each suite.
func requireDisposableWorkspace() {
	config.InitConfig(config.DefaultConfigFile())

	// auth.AccessToken is what the binary under test resolves: the environment,
	// then the keychain a browser login wrote, then the config file. Reading
	// config.Auth.AccessToken alone would miss a keychain login and wave the run
	// through as credential-less.
	token := auth.AccessToken()

	var (
		workspace  *client.Workspace
		resolveErr error
	)
	if token != "" {
		workspace, resolveErr = resolveWorkspace(token)
	}

	if err := e2eguard.Verdict(token != "", workspace, resolveErr, os.Getenv(e2eguard.AllowEnv)); err != nil {
		fmt.Println("e2e:", err)
		os.Exit(1)
	}

	// Name the target on every run, so a wrong token is visible in the log of a
	// suite that passed the gate.
	if workspace != nil {
		fmt.Printf("e2e: workspace %q (%s), environment %q\n", workspace.Name, workspace.ID, workspace.Environment)
	}
}

func resolveWorkspace(token string) (*client.Workspace, error) {
	apiClient, err := client.New(
		token,
		client.WithBaseURL(config.GetConfig().APIURL),
		client.WithUserAgent("rudder-cli-test"),
	)
	if err != nil {
		return nil, fmt.Errorf("creating api client: %w", err)
	}

	return apiClient.Workspaces.GetByAuthToken(context.Background())
}

// sweepSeededConnections runs removeSeededConnections outside any test, which
// TestMain has no *testing.T for. Any failure exits before a suite runs.
func sweepSeededConnections() {
	t := &mainTB{}
	removeSeededConnections(t, retlClient.NewRudderRETLStore(newAccountsAPIClient(t)))
	if t.failed {
		os.Exit(1)
	}
}

// mainTB implements only the testing.TB methods the sweep's helpers and
// testify reach; the embedded nil TB panics on any other, loudly.
type mainTB struct {
	testing.TB
	failed bool
}

func (*mainTB) Helper()      {}
func (*mainTB) Name() string { return "TestMain" }
func (*mainTB) FailNow()     { os.Exit(1) }

func (tb *mainTB) Errorf(format string, args ...any) {
	tb.failed = true
	fmt.Printf(format+"\n", args...)
}

// allowManagedResidue lets remote state loading see every managed kind a
// previous run could have left behind in the shared workspace, so the destroy
// each live test opens with can remove it.
//
// Unverified destinations: destinations are GA, so remote destination state
// loads on every apply, destroy and dry-run, even in tests that touch no
// destinations. TestDestinationsApply creates managed
// attentive_tag/http/rs/salesforce destinations; if its cleanup destroy fails,
// only s3 is registered on the next run and the residue fails the whole load.
//
// Keep this with the tests rather than as CI repository variables, so the
// requirement travels with the code. Callers still set
// RUDDERSTACK_CLI_EXPERIMENTAL themselves for their own flags.
func allowManagedResidue(t *testing.T) {
	t.Helper()

	t.Setenv("RUDDERSTACK_CLI_EXPERIMENTAL", "true")
	t.Setenv("RUDDERSTACK_X_UNVERIFIED_DESTINATIONS", "true")
}
