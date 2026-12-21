package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"

	"github.com/rudderlabs/rudder-iac/api/client"
	retlClient "github.com/rudderlabs/rudder-iac/api/client/retl"
	"github.com/rudderlabs/rudder-iac/cli/internal/project/importer"
	"github.com/rudderlabs/rudder-iac/cli/internal/providers/retl/connection"
)

// customerioImportSeedPrefix starts the name of every account and destination
// the import step seeds, so a run that died before cleanup can be swept.
const customerioImportSeedPrefix = "rudder-cli e2e cio import"

// customerioImportSeeds are the unmanaged resources the import step seeds.
type customerioImportSeeds struct {
	name                                   string
	accountID, destinationID, connectionID string
}

// importCustomerioAudience seeds an unmanaged DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY
// account, a version 2 customerio_audience destination linked to it and a rETL
// connection from the managed table source, then runs `import workspace` and
// applies what it writes. The destination must come out as version 2 with an
// "#account:" reference to the imported account spec, and the connection
// with a "#destination:" reference to the imported destination. Apply must
// adopt all three, and the project must then converge.
//
// `import workspace` writes every importable resource in the workspace, and
// every importable connection into one file, so the output is pruned to the
// three seeds before the apply, as TestAccountsImportWorkspace prunes it.
//
// managedDir is the project the suite last applied. Import refuses a project
// that is out of sync, so it starts from a copy of it.
func importCustomerioAudience(t *testing.T, executor *CmdExecutor, managedDir string, varFiles []string, cio customerioAudienceCredentials, audienceID int) {
	t.Helper()

	var (
		ctx       = context.Background()
		apiClient = newAccountsAPIClient(t)
		store     = retlClient.NewRudderRETLStore(apiClient)
		seeds     = seedCustomerioAudienceImport(t, apiClient, store, cio, audienceID)
	)

	projectDir := t.TempDir()
	copyFixtureDir(t, managedDir, projectDir)

	importArgs := []string{"import", "workspace", "-l", projectDir}
	for _, varFile := range varFiles {
		importArgs = append(importArgs, "--var-file", varFile)
	}
	out, err := executor.Execute(cliBinPath, importArgs...)
	require.NoError(t, err, "import workspace failed: %s", out)
	assertNoCustomerioSecret(t, "import output", string(out), cio)

	importedDir := filepath.Join(projectDir, importer.ImportedDir)
	accountPath, accountSpec := findImportedSpec(t, importedDir, "accounts", seeds.name)
	destinationPath, destinationSpec := findImportedSpec(t, importedDir, "destinations", seeds.name)
	var (
		accountID       = importedSpecID(t, accountSpec)
		destinationID   = importedSpecID(t, destinationSpec)
		connectionsPath = filepath.Join(importedDir, "retl", connection.ImportPath)
		connectionSpec  = keepImportedConnection(t, connectionsPath, seeds.connectionID)
	)

	assert.Contains(t, accountSpec, "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY")
	assert.Contains(t, destinationSpec, "definition_version: 2")
	assert.Contains(t, destinationSpec, "#account:"+accountID,
		"the destination must reference the imported account spec, got:\n%s", destinationSpec)
	assert.NotContains(t, destinationSpec, seeds.accountID,
		"the account's remote id must not survive into the destination spec")
	assert.Contains(t, connectionSpec, "#destination:"+destinationID,
		"the connection must reference the imported destination spec, got:\n%s", connectionSpec)
	assert.Contains(t, connectionSpec, "#retl-source-table:"+retlTableExternalID,
		"the connection must reference the managed table source, got:\n%s", connectionSpec)

	// Scan before pruning, so every file the import wrote is checked.
	assertNoCustomerioSecretOnDisk(t, projectDir, cio)
	pruneImportedFiles(t, importedDir, accountPath, destinationPath, connectionsPath)

	applyVarFiles := append(slices.Clone(varFiles), accountSecretsVarFile(t, accountSpec, cio))
	applyCustomerioProject(t, executor, projectDir, applyVarFiles)

	account, err := apiClient.Accounts.Get(ctx, seeds.accountID)
	require.NoError(t, err, "the seeded account must still exist after apply")
	assert.Equal(t, accountID, account.ExternalID, "apply must adopt the seeded account")

	destination, err := apiClient.Destinations.Get(ctx, seeds.destinationID)
	require.NoError(t, err, "the seeded destination must still exist after apply")
	assert.Equal(t, destinationID, destination.ExternalID, "apply must adopt the seeded destination")
	assert.Equal(t, int64(2), destination.Version)

	adopted, err := store.GetConnection(ctx, seeds.connectionID)
	require.NoError(t, err, "the seeded connection must still exist after apply")
	assert.NotEmpty(t, adopted.ExternalID, "apply must adopt the seeded connection")

	assertOnlySecretsReapply(t, executor, projectDir, applyVarFiles)
}

// seedCustomerioAudienceImport creates the unmanaged account, destination and
// connection. Each is deleted on cleanup unless apply adopted it, which leaves
// it to the suite's destroy. Cleanups run last in, first out, so the
// connection goes before the destination and the destination before the
// account.
func seedCustomerioAudienceImport(t *testing.T, apiClient *client.Client, store retlClient.RETLStore, cio customerioAudienceCredentials, audienceID int) customerioImportSeeds {
	t.Helper()

	var (
		ctx   = context.Background()
		seeds = customerioImportSeeds{name: fmt.Sprintf("%s %d", customerioImportSeedPrefix, time.Now().UnixNano())}
	)

	options, err := json.Marshal(map[string]any{"siteId": cio.siteID, "region": cio.region})
	require.NoError(t, err)
	secret, err := json.Marshal(map[string]any{"apiKey": cio.apiKey, "appApiKey": cio.appAPIKey})
	require.NoError(t, err)
	account, err := apiClient.Accounts.Create(ctx, &client.CreateAccountRequest{
		AccountDefinitionName: "DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY",
		Name:                  seeds.name,
		Options:               options,
		Secret:                secret,
	})
	require.NoError(t, err, "seeding an unmanaged Customer.io Audience account")
	seeds.accountID = account.ID
	t.Cleanup(func() {
		current, err := apiClient.Accounts.Get(context.Background(), seeds.accountID)
		if err != nil || current.ExternalID != "" {
			return
		}
		assert.NoError(t, apiClient.Accounts.Delete(context.Background(), seeds.accountID), "deleting the seeded account")
	})

	config, err := json.Marshal(map[string]any{
		"rudderAccountId": account.ID,
		"connectionMode":  map[string]any{"warehouse": "cloud"},
	})
	require.NoError(t, err)
	destination, err := apiClient.Destinations.Create(ctx, &client.Destination{
		Name:      seeds.name,
		Type:      "CUSTOMERIO_AUDIENCE",
		Version:   2,
		IsEnabled: true,
		Config:    config,
	})
	require.NoError(t, err, "seeding an unmanaged version 2 Customer.io Audience destination")
	seeds.destinationID = destination.ID
	t.Cleanup(func() {
		current, err := apiClient.Destinations.Get(context.Background(), seeds.destinationID)
		if err != nil || current.ExternalID != "" {
			return
		}
		assert.NoError(t, apiClient.Destinations.Delete(context.Background(), seeds.destinationID), "deleting the seeded destination")
	})

	seeded, err := store.CreateConnection(ctx, &retlClient.CreateRETLConnectionRequest{
		SourceID:          managedRETLSource(t, retlClient.TableSourceType, retlTableExternalID).ID,
		DestinationID:     destination.ID,
		Enabled:           lo.ToPtr(true),
		Schedule:          retlClient.Schedule{Type: retlClient.ScheduleTypeBasic, EveryMinutes: lo.ToPtr(30)},
		SyncBehaviour:     lo.ToPtr(retlClient.SyncBehaviourMirror),
		Identifiers:       []retlClient.Mapping{{From: "id", To: "id"}},
		Mappings:          []retlClient.Mapping{{From: "email", To: "email"}},
		DestinationConfig: json.RawMessage(fmt.Sprintf(`{"audienceId": %d}`, audienceID)),
	})
	require.NoError(t, err, "seeding an unmanaged rETL connection to the seeded destination")
	require.Empty(t, seeded.ExternalID, "a seed must be unmanaged")
	seeds.connectionID = seeded.ID
	t.Cleanup(func() {
		current, err := store.GetConnection(context.Background(), seeds.connectionID)
		if err != nil || current.ExternalID != "" {
			return
		}
		assert.NoError(t, store.DeleteConnection(context.Background(), seeds.connectionID), "deleting the seeded connection")
	})

	return seeds
}

// removeLeakedCustomerioImportSeeds deletes the unmanaged seeds of a run that
// died before its cleanup. A seeded connection on the managed table source
// stops destroy from deleting the source, so the suite runs this before its
// opening destroy.
//
// It deletes only these: an unmanaged connection on a destination whose name
// starts with customerioImportSeedPrefix, managed or not, since an apply cut
// short can adopt the destination before the connection; an unmanaged
// destination with that prefix; and an unmanaged account with that prefix. A
// managed destination or account is left to destroy.
func removeLeakedCustomerioImportSeeds(t *testing.T) {
	t.Helper()

	var (
		ctx       = context.Background()
		apiClient = newAccountsAPIClient(t)
		store     = retlClient.NewRudderRETLStore(apiClient)
	)

	destinations, err := apiClient.Destinations.GetAll(ctx)
	require.NoError(t, err, "listing destinations")
	for _, destination := range destinations {
		if !strings.HasPrefix(destination.Name, customerioImportSeedPrefix) {
			continue
		}
		for _, id := range unmanagedConnectionIDs(t, store, destination.ID) {
			require.NoError(t, store.DeleteConnection(ctx, id), "deleting leaked connection %s", id)
		}
		if destination.ExternalID != "" {
			continue
		}
		require.NoError(t, apiClient.Destinations.Delete(ctx, destination.ID), "deleting leaked destination %s", destination.ID)
	}

	accounts, err := apiClient.Accounts.ListAll(ctx, client.WithHasExternalID(false))
	require.NoError(t, err, "listing unmanaged accounts")
	for _, account := range accounts {
		if !strings.HasPrefix(account.Name, customerioImportSeedPrefix) {
			continue
		}
		require.NoError(t, apiClient.Accounts.Delete(ctx, account.ID), "deleting leaked account %s", account.ID)
	}
}

// importedSpecID reads spec.id from a scaffolded spec.
func importedSpecID(t *testing.T, raw string) string {
	t.Helper()

	var parsed struct {
		Spec struct {
			ID string `yaml:"id"`
		} `yaml:"spec"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(raw), &parsed))
	require.NotEmpty(t, parsed.Spec.ID, "scaffolded spec has no id:\n%s", raw)
	return parsed.Spec.ID
}

// keepImportedConnection rewrites the scaffolded connections file to hold only
// the connection import mapped to remoteID, in spec.connections and in
// metadata.import alike, and returns the rewritten file.
func keepImportedConnection(t *testing.T, path, remoteID string) string {
	t.Helper()

	raw, err := os.ReadFile(path)
	require.NoError(t, err, "import must scaffold %s", path)

	var doc map[string]any
	require.NoError(t, yaml.Unmarshal(raw, &doc))

	var localID string
	metadata, _ := doc["metadata"].(map[string]any)
	imports, _ := metadata["import"].(map[string]any)
	workspaces, _ := imports["workspaces"].([]any)
	for _, w := range workspaces {
		workspace, _ := w.(map[string]any)
		resources, _ := workspace["resources"].([]any)
		workspace["resources"] = lo.Filter(resources, func(r any, _ int) bool {
			resource, _ := r.(map[string]any)
			if resource["remote_id"] != remoteID {
				return false
			}
			urn, _ := resource["urn"].(string)
			localID = strings.TrimPrefix(urn, connection.ResourceType+":")
			return true
		})
	}
	require.NotEmpty(t, localID, "the connections file must map the seeded connection %s:\n%s", remoteID, raw)

	spec, _ := doc["spec"].(map[string]any)
	connections, _ := spec["connections"].([]any)
	spec["connections"] = lo.Filter(connections, func(c any, _ int) bool {
		conn, _ := c.(map[string]any)
		return conn["id"] == localID
	})
	require.Len(t, spec["connections"], 1, "the connections file must hold the seeded connection %s", localID)

	filtered, err := yaml.Marshal(doc)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(path, filtered, 0o644))
	return string(filtered)
}

// pruneImportedFiles deletes every file under importedDir except keep. The
// import manifest and the scaffolded var file go too: the kept specs carry
// their own metadata.import, and the apply gets its own var file.
func pruneImportedFiles(t *testing.T, importedDir string, keep ...string) {
	t.Helper()

	err := filepath.WalkDir(importedDir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() || slices.Contains(keep, path) {
			return err
		}
		return os.Remove(path)
	})
	require.NoError(t, err)
}

// accountSecretsVarFile writes the Customer.io keys under the variable names
// the scaffolded account spec references.
func accountSecretsVarFile(t *testing.T, accountSpec string, cio customerioAudienceCredentials) string {
	t.Helper()

	var parsed struct {
		Spec struct {
			Config map[string]any `yaml:"config"`
		} `yaml:"spec"`
	}
	require.NoError(t, yaml.Unmarshal([]byte(accountSpec), &parsed))

	vars := map[string]any{}
	for key, value := range map[string]string{"apiKey": cio.apiKey, "appApiKey": cio.appAPIKey} {
		written, _ := parsed.Spec.Config[key].(string)
		reference := varReference.FindStringSubmatch(written)
		require.NotNil(t, reference, "%s must be exported as a {{ .VAR }} reference", key)
		vars[reference[1]] = value
	}
	return writeVarFile(t, vars)
}

func assertNoCustomerioSecret(t *testing.T, where, content string, cio customerioAudienceCredentials) {
	t.Helper()

	for _, secret := range []string{cio.apiKey, cio.appAPIKey} {
		if strings.Contains(content, secret) {
			t.Errorf("a Customer.io key leaked into %s", where)
		}
	}
}

func assertNoCustomerioSecretOnDisk(t *testing.T, dir string, cio customerioAudienceCredentials) {
	t.Helper()

	err := filepath.WalkDir(dir, func(path string, entry os.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		assertNoCustomerioSecret(t, strings.TrimPrefix(path, dir), string(content), cio)
		return nil
	})
	require.NoError(t, err)
}
