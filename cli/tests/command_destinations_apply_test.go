package tests

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/rudderlabs/rudder-iac/api/client"
	"github.com/rudderlabs/rudder-iac/cli/internal/config"
	"github.com/rudderlabs/rudder-iac/cli/tests/demo"
	"github.com/rudderlabs/rudder-iac/cli/tests/helpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// destinationSnapshotIgnore are the volatile upstream fields excluded from the
// snapshot comparison: server-assigned id, workspace scoping, definition version
// and its lifecycle advisory, and timestamps. Write-only secrets (e.g. S3 access
// keys) are never returned by the API, so they never appear here.
//
// A key recorded in a snapshot is still required to come back: ignoring it drops
// the value comparison, not the presence check. The one asymmetry is that an
// ignored key may be *extra* in the response, which is what keeps versionInfo
// harmless — the API only attaches it once a destination's stored major falls
// behind its definition's current one, so it is absent from every snapshot here.
//
// Backend-derived keys the CLI never sends, such as useNativeSDK (set from
// connectionMode), are deliberately kept in the snapshots rather than ignored,
// so the stored values stay visible and a change in the derivation fails here.
var destinationSnapshotIgnore = []string{"id", "workspaceId", "version", "versionInfo", "createdAt", "updatedAt"}

// destinationRawSecrets are literal secret values from the var file that must
// never surface in CLI output.
var destinationRawSecrets = []string{
	"123456789012345",
	"1234567890123456",
	"6543210987654321",
	"AW-123456789",
	"AW-987654321",
	"C0000000000000000001",
	"C0000000000000000002",
	"C0000000000000000011",
	"C0000000000000000012",
	"G-E2ECREATE1",
	"G-E2EUPDATE1",
	"RUDDER_CLI_E2E_SNOWFLAKE_AZURE_USER",
	"RUDDER_CLI_E2E_SNOWFLAKE_GCP_USER",
	"RUDDER_CLI_E2E_SNOWFLAKE_KEYPAIR_USER",
	"RUDDER_CLI_E2E_SNOWFLAKE_S3_KEYS_USER",
	"RUDDER_CLI_E2E_SNOWFLAKE_USER",
	"X-Api-Key",
	"activeCampaignActidUpdatedXXXXX",
	"activeCampaignActidXXXXXXXXXXXX",
	"android-key",
	"android-key-updated",
	"ios-android-key",
	"ios-android-key-updated",
	"rudder-cli-e2e-app-key",
	"rudder-cli-e2e-app-key-updated",
	"rudderCliE2eAmFullKey",
	"rudderCliE2eAmFullKeyUpdated",
	"rudderCliE2eApiKey",
	"rudderCliE2eApiKeyUpdated",
	"rudderCliE2eHttpBasicUsername",
	"rudderCliE2eHttpHeaderFrom",
	"rudderCliE2eHubId",
	"rudderCliE2eHubIdUpdated",
	"rudderCliE2eLegacyPixelId",
	"rudderCliE2eLegacyPixelIdUpdated",
	"rudderCliE2ePostgresAzureUser",
	"rudderCliE2ePostgresGcsUser",
	"rudderCliE2ePostgresMinioUser",
	"rudderCliE2ePostgresS3KeysUser",
	"rudderCliE2ePostgresS3RoleUser",
	"rudderCliE2ePostgresUser",
	"rudderCliE2eRsIamClusterUser",
	"rudderCliE2eRsIamServerlessUser",
	"rudderCliE2eRsOwnStorageRoleUser",
	"rudderCliE2eRsOwnStorageUser",
	"rudderCliE2eRsSshDbUser",
	"rudderCliE2eRsSshUser",
	"rudderCliE2eRsSshUserUpdated",
	"rudderCliE2eRsUser",
	"rudderCliE2eServiceUser",
	"rudderCliE2eServiceUserUpdated",
	"rudderCliE2eSiteId",
	"rudderCliE2eSiteIdUpdated",
	"web-android-key",
	"web-android-key-updated",
	"webhookHeaderTokenXXXXXXXXXXXX",
	"mpTokenXXXXXXXXXXXXXXXXXXXXXX",
	"mpGdprApiTokenXXXXXXXXXXXXXXXX",
	"mpServiceAccountSecretXXXXXXXX",
	"hsAccessTokenXXXXXXXXXXXXXXXXX",
	"iterableRegisterDeviceKeyXXXXX",
	"fbPixelAccessTokenXXXXXXXXXXXX",
	"intercomApiKeyXXXXXXXXXXXXXXXX",
	"phcPosthogApiKeyXXXXXXXXXXXXXX",
	"customerioApiKeyXXXXXXXXXXXXXX",
	"tiktokAdsAccessTokenXXXXXXXXXX",
	"brazeRestApiKeyXXXXXXXXXXXXXX",
	"activeCampaignApiKeyXXXXXXXXXX",
	"activeCampaignEventKeyXXXXXXXX",
	"ga4ApiSecretXXXXXXXXXXXXXXXX",
	"AKIAXXXXXXXXXXXXXXXX",
	"wJalrXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX",
	"httpBasicPasswordXXXXXXXXXXXX",
	"httpBearerTokenXXXXXXXXXXXXXXX",
	"httpApiKeyValueXXXXXXXXXXXXXXX",
	"rsPasswordXXXXXXXXXXXXXXXXXXXX",
	"AKIARSXXXXXXXXXXXXXX",
	"rsSecretAccessKeyXXXXXXXXXXXXXXXXXXXXXXXXX",
	"attentiveTagApiKeyXXXXXXXXXXXX",
	"customerioAudienceApiKeyXXXXXX",
	"customerioAudienceAppApiKeyXXX",
	"confluentCloudApiKeyXXXXXXXXXX",
	"confluentCloudApiSecretXXXXXXX",
	"not-a-real-key",
	"rudder-cli-e2e@example.iam.gserviceaccount.com",
	"000000000000000000000",
	"not-a-real-google-pubsub-key",
	"rudder-cli-google-pubsub-e2e@example.iam.gserviceaccount.com",
	"111111111111111111111",
	"facebookConversionsAccessTokenXXX",
	"kafkaPasswordXXXXXXXXXXXX",
	"AKIAKINESISXXXXXXXXX",
	"kinesisSecretAccessKeyXXXXXXXXXXXXXXXXXXXX",
	"marketoClientSecretXXXXXXXXXXX",
	"salesforcePasswordXXXXXXXXXXXX",
	"salesforceInitialAccessTokenXX",
	"statsigSecretKeyXXXXXXXXXXXXXX",
	"zendeskApiTokenXXXXXXXXXXXXXXX",
	"redisPasswordXXXXXXXXXXXXXXXXX",
	"redisCaCertificateXXXXXXXXXXXX",
	"snowflakePasswordXXXXXXXXXXXXX",
	"snowflakePrivateKeyXXXXXXXXXXX",
	"snowflakeKeyPassphraseXXXXXXXX",
	"snowpipeStreamingPrivateKeyXXXXXXXXXX",
	"snowpipeKeyPassphraseXXXXXXXXX",
	"AKIASNOWFLAKEXXXXXXX",
	"snowflakeSecretAccessKeyXXXXXXXXXXXXXXXXXX",
	"snowflake-dummy",
	"snowflakeAzureAccountKeyXXXXXX",
	"snowflakeAzureSasTokenXXXXXXXX",
	"bqstream-dummy",
	"bq-dummy",
	"postgresPasswordXXXXXXXXXXXXXX",
	"AKIAPOSTGRESXXXXXXXX",
	"postgresSecretAccessKeyXXXXXXXXXXXXXXXXXXX",
	"postgres-dummy",
	"postgresAzureAccountKeyXXXXXXX",
	"postgresAzureSasTokenXXXXXXXXX",
	"postgresMinioAccessKeyIdXXXXXX",
	"postgresMinioSecretAccessKeyXX",
	"googlesheets-dummy",
	"AKIADATALAKEXXXXXXXX",
	"s3DatalakeSecretAccessKeyXXXXXXXXXXXXXXXXX",
	"rudderCliE2eAppToken",
	"metrics.example.com",
	"metrics-updated.example.com",
	"heartbeat.example.com",
	"heartbeat-updated.example.com",
	"rudderCliE2eOrgId",
	"rudderCliE2eOrgIdUpdated",
	"rudderCliE2eAudienceSiteId",
	"rudderCliE2eAudienceSiteIdUpdated",
	"UA-123456-1",
	"UA-654321-2",
	"OPT-E2ECREATE",
	"OPT-E2EUPDATE",
	"GTM-E2ECREATE",
	"GTM-E2EUPDATE",
	"rudderCliE2eGtmAuthToken",
	"rudderCliE2eGtmAuthTokenUpdated",
	"rudderCliE2eAppId",
	"rudderCliE2eAppIdUpdated",
	"rudderCliE2eAndroidKey",
	"rudderCliE2eAndroidKeyUpdated",
	"rudderCliE2eIosKey",
	"rudderCliE2eIosKeyUpdated",
	"rudderCliE2eDeviceAppId",
	"rudderCliE2eDeviceAppIdUpdated",
	"rudderCliE2eDeviceAndroidKey",
	"rudderCliE2eDeviceAndroidKeyUpdated",
	"rudderCliE2eDeviceIosKey",
	"rudderCliE2eDeviceIosKeyUpdated",
	"kafka-1.rudder-cli-e2e.internal,kafka-2.rudder-cli-e2e.internal",
	"rudderCliE2eKafkaUser",
	"kafka-avro.rudder-cli-e2e.internal",
	"kafka-ssh.rudder-cli-e2e.internal",
	"rudderCliE2eKafkaSshUser",
	"rudderCliE2eKafkaSshUserUpdated",
	"rudderCliE2eFullPartner",
	"rudderCliE2eFullPartnerUpdated",
	"marketo-client-id",
	"ZN_rudderCliE2eFullProject",
	"ZN_rudderCliE2eFullProjectUpdated",
	"rudder-cli-e2e@example.com",
	"https://rudderclie2e@o0.ingest.sentry.io/0",
	"https://rudderclie2eupdated@o0.ingest.sentry.io/1",
	"https://hooks.slack.com/services/T000/B000/example",
	"https://hooks.slack.com/services/T000/B111/orders",
	"RUDDER_CLI_E2E_SNOWPIPE_USER",
	"rudderCliE2eAccount",
	"rudderCliE2eAccountUpdated",
}

// assertNoRawSecrets fails if any write-only secret appears in CLI output. Both
// apply and destroy render plans, so both are leak surfaces.
func assertNoRawSecrets(t *testing.T, out []byte) {
	t.Helper()
	for _, secret := range destinationRawSecrets {
		assert.NotContains(t, string(out), secret, "raw secret must never appear in CLI output")
	}
}

// TestDestinationsApply drives the destination provider end-to-end against a live
// stack: apply create → apply update.
// All destination specs live side by side under one folder and are applied
// together (like the catalog e2e applies events, properties, etc. in one shot),
// then the managed destinations are snapshot-compared upstream via
// DestinationSnapshotTester — the same file-manager + count-guard +
// per-resource-compare structure verifyState uses. Destinations are GA, while
// UnverifiedDestinations remains enabled here because these fixtures include
// unverified destination types such as rs and salesforce. Key-auth specs
// reference secrets via {{ .VAR }} placeholders resolved at apply time.
//
// Gated behind RUN_DESTINATION_E2E because it needs a live stack with support for
// the unverified fixture set, and the destroy below would otherwise wipe the
// workspace before the (failing) apply on a stack without that support. The skip
// must come before the destroy.
func TestDestinationsApply(t *testing.T) {
	if os.Getenv("RUN_DESTINATION_E2E") != "1" {
		t.Skip("set RUN_DESTINATION_E2E=1 with a live destination-enabled stack; current fixtures include unverified destination types")
	}

	t.Setenv("RUDDERSTACK_X_UNVERIFIED_DESTINATIONS", "true")
	t.Setenv("RUDDERSTACK_CLI_EXPERIMENTAL", "true")

	// These literals are fixture credentials that must never surface in CLI
	// output — the suite asserts that below. Registering them here masks them
	// in the demo journal too, before the value can reach disk.
	demo.RedactLiterals(destinationRawSecrets...)

	executor, err := NewCmdExecutor("")
	require.NoError(t, err)

	projectDir := filepath.Join("testdata", "destinations")
	varFile := filepath.Join(projectDir, "destinations.vars.yaml")

	out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
	require.NoError(t, err, "destroy failed: %s", out)
	assertNoRawSecrets(t, out)

	// A leftover unverified destination breaks other e2e tests' destroy when
	// UnverifiedDestinations is off. Registered after t.Setenv so the flags still
	// hold when this cleanup runs. assert (not require) avoids FailNow mid-cleanup.
	t.Cleanup(func() {
		out, err := executor.Execute(cliBinPath, "destroy", "--confirm=false")
		assert.NoError(t, err, "cleanup destroy failed: %s", out)
		assertNoRawSecrets(t, out)
	})

	apply := func(t *testing.T, dir string) {
		t.Helper()
		out, err := executor.Execute(cliBinPath, "apply", "-l",
			filepath.Join(projectDir, dir), "--var-file", varFile, "--confirm=false")
		require.NoError(t, err, "%s apply failed: %s", dir, out)
		assertNoRawSecrets(t, out)
	}

	t.Run("apply create", func(t *testing.T) {
		apply(t, "create")
		verifyDestinationState(t, "create")
	})

	t.Run("apply update", func(t *testing.T) {
		apply(t, "update")
		verifyDestinationState(t, "update")
	})
}

// verifyDestinationState snapshot-compares the managed destinations against
// testdata/expected/upstream/destinations/<dir>, mirroring verifyState.
func verifyDestinationState(t *testing.T, dir string) {
	t.Helper()

	config.InitConfig(config.DefaultConfigFile())
	apiClient, err := client.New(
		config.GetConfig().Auth.AccessToken,
		client.WithBaseURL(config.GetConfig().APIURL),
		client.WithRegionDiscovery(),
		client.WithUserAgent("rudder-cli-test"),
	)
	require.NoError(t, err)

	expectedStateDir := filepath.Join("testdata", "expected", "upstream", "destinations", dir)
	fileManager, err := helpers.NewSnapshotFileManager(expectedStateDir)
	require.NoError(t, err)

	tester := helpers.NewDestinationSnapshotTester(
		apiClient.Destinations,
		fileManager,
		destinationSnapshotIgnore,
	)
	assert.NoError(t, tester.SnapshotTest(context.Background()),
		"upstream destination state verification failed for %q", dir)
}
