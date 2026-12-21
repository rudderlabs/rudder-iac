# Conventions

> Coding conventions and naming schemes — things a linter can't catch.
> Append-only. Agent-authored sections may optionally carry an HTML-comment tag
> (e.g., `<!-- pr:<id> -->`) identifying the writer/PR/run; human-authored
> sections are conventionally left untouched by automated runs.

## RUD-2739 Naming And Layout Conventions
<!-- ticket:RUD-2739 -->
- CLI command packages expose constructors as `NewCmd*` and assemble subcommands in a central root wiring file; command `Use` strings mirror product vocabulary (for example `tp`, `data-graphs`, `retl-sources`). Ref: `cli/internal/cmd/root.go` (`init`, `rootCmd`), `cli/internal/cmd/trackingplan/trackingplan.go` (`NewCmdTrackingPlan`), `cli/internal/cmd/project/apply/apply.go` (`NewCmdApply`).
- Command lifecycle is split intentionally across `PreRunE` (dependency/bootstrap/validation) and `RunE` (execution/side effects), with telemetry deferred at command scope. Ref: `cli/internal/cmd/project/apply/apply.go` (`NewCmdApply`).
- Provider architecture is directory-oriented by domain (`datacatalog`, `retl`, `transformations`, `datagraph`), and each provider owns subfolders for `handlers`, `rules`, `model`, and often domain-specific orchestration utilities. Ref: `cli/internal/providers/retl/provider.go` (`Provider`), `cli/internal/providers/transformations/provider.go` (`Provider`).
- Resource naming differentiates local vs remote identity consistently: local `ID`, remote `RemoteID`, externally stable `ExternalID`, and canonical graph key `URN`. Ref: `cli/internal/providers/transformations/model/library.go` (`LibraryResource`, `LibraryState`), `cli/internal/providers/transformations/model/transformation.go` (`TransformationResource`, `TransformationState`), `cli/internal/resources/state/state.go` (`State.AddResource`).
- Handler contracts rely on exported `HandlerMetadata` carrying `ResourceType`/spec metadata; this keeps handler registration declarative and avoids duplicated string constants at call sites. Ref: `cli/internal/providers/transformations/handlers/library/handler.go` (`HandlerMetadata`), `cli/internal/providers/transformations/handlers/transformation/handler.go` (`HandlerMetadata`).
- API package style uses noun structs + plural service types (`Account`/`accounts`, `AccountsPage`) with shared transport primitives in `service`, keeping endpoint files thin and consistent. Ref: `api/client/accounts.go` (`Account`, `accounts`, `AccountsPage`), `api/client/service.go` (`service`).
- Test placement uses co-located unit tests (`*_test.go`) for package behavior plus dedicated cross-package E2E under `cli/tests`, where `TestMain` builds the binary once and scenarios are snapshot-driven. Ref: `cli/tests/main_test.go` (`TestMain`), `cli/tests/README.md` (scenario and snapshot layout), `cli/tests/helpers/file_manager.go` (`StateFileManager`).
- Snapshot file naming in E2E follows URN-derived filenames and splits expected artifacts by concern (`expected/state` vs `expected/upstream`), enabling deterministic diffing of local-state and API-state regressions separately. Ref: `cli/tests/README.md` ("URN-based filename convention", snapshot sections).
- Error-display convention at process boundary distinguishes normal errors from machine-output flows via `SilentError`, so JSON-producing commands can fail with non-zero exits without extra stderr noise. Ref: `cli/internal/cmd/root.go` (`Execute`), `cli/internal/cmd/cmderrors/errors.go` (`SilentError`).

## INT-6489 — Destination Version Field Naming
<!-- ticket:INT-6489 -->
- Destination versioning fields follow the public API client convention of exported Go fields with camelCase JSON tags: `version`, `versionInfo`, `status`, `action`, `retirementDate`, and `migrationDocsUrl`.
- Optional destination version metadata uses pointer fields for optional date/URL values, matching `omitempty` semantics instead of inventing sentinel zero values.
- `VersionInfo` is an exported `api/client` package type so callers can directly consume destination version status, action, retirement date, and migration docs URL metadata.

## RUD-2899 — DataGraph Rule Documentation Coverage
<!-- ticket:RUD-2899 -->
- When maintaining project-level gatekeeper rule docs/tests, include the DataGraph V1 match pattern (`kind: data-graph`, `version: rudder/v1`) now that DataGraph is always available.
- Rule documentation coverage should stay aligned for rules such as `project/duplicate-urn`, `project/manifest-inline-conflict`, and `project/metadata-syntax-valid`; the ruledoc gatekeeper test helper patterns are the companion surface to keep in sync.
## DEX-456 — SDK ID Initialism Style
<!-- ticket:DEX-456 -->
- The Go SDK uses fully capitalized `ID` initialisms in identifiers and JSON field helpers. New account-related SDK fields and helpers should follow that existing `ID` spelling rather than mixed-case variants.

## DEX-591 — Destination Onboarding E2E Guidance
<!-- ticket:DEX-591 -->
- Destination onboarding E2E guidance should require live snapshot capture when a destination-enabled stack is available, but may document an explicit deferral reason when live stack credentials are unavailable.
- Destination E2E coverage should focus on each destination's meaningful config variations and complement, not duplicate, exhaustive `definition_test.go` validation/unit coverage.

## DEX-623 — Accounts E2E CI Enforcement
<!-- ticket:DEX-623 -->
- `TestAccountsApply` is expected to run under the normal live-backend `make test-e2e` / `make test-all` CI flow; it should not be guarded by `RUN_ACCOUNT_E2E`.
- `TestAccountsImportWorkspace` also runs ungated in the normal e2e CI flow. It must set `RUDDERSTACK_X_IMPORT_MERGE=true` because `import workspace` only writes `imported/import-manifest.yaml` under the `importMerge` experimental flag, and the test rewrites that manifest.
- Don't gate an e2e test on an env var no CI job sets: it silently skips forever. A gate a workflow sets from a repository variable on purpose, such as `RUN_DESTINATION_E2E` or `RUN_CONNECTION_E2E`, is an off switch for a destructive suite and stays.
- The accounts E2E tests set their required account feature flags inside the tests via `t.Setenv`, so local CLI subprocesses inherit account support without workflow-level environment gates.
- Outside the intended disposable CI workspace, prefer compile-only E2E validation such as `go test ./cli/tests -run '^$'` for accounts test changes because the live tests call `destroy` against the configured RudderStack workspace.

## DEX-661 — Destination Export Validation Safety
<!-- ticket:DEX-661 -->
- For destination export/import changes, avoid running full `make test-e2e` in non-disposable autonomous environments because destination/account E2E flows can mutate or destroy the configured RudderStack workspace when live credentials are present.
- Prefer focused unit tests, snapshot fixture inspection, and compile-only E2E validation such as `go test ./cli/tests -run '^$'` unless an explicitly disposable live workspace is available.

## DEX-499 — GCS Destination Source-Type Ownership
<!-- ticket:DEX-499 -->
- GCS destination definitions should retain only the CLI-owned event-stream source types: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `react_native`, `flutter`, `cordova`, and `cloud`.
- Upstream GCS source types `amp`, `warehouse`, and `shopify` are intentionally excluded from the CLI definition until ownership/mapping is explicit.
- Supported GCS connection modes are cloud-only for all retained source types.
## DEX-498 — Facebook Conversions Destination Validation
<!-- ticket:DEX-498 -->
- For `facebook_conversions`, keep config validation aligned with upstream `schema.json` rather than Terraform-only prose; for example, `test_event_code` should keep schema-derived max-length/pattern validation but not add a `required_if` rule solely because `test_destination` is true.

## DEX-505 — Google Pub/Sub Destination Naming And Validation
<!-- ticket:DEX-505 -->
- Google Pub/Sub uses CLI type and definition directory `googlepubsub`, matching `lowercase(APIType)` and the integrations-config directory. Terraform registers the destination under `google_pubsub`, but the CLI's resource identity follows the API type — as it does for every other definition — so the terraform name is not carried over.
- For Google Pub/Sub `project_id`, prefer `required,dynamic_or_pattern=single_line_100` over adding a near-duplicate single-line 1–100 pattern; `required` supplies the non-empty constraint while the shared named pattern rejects line breaks and over-100-character values.

## DEX-516 — Kinesis Auth Validation Shape
<!-- ticket:DEX-516 -->
- Kinesis uses flat local YAML auth fields instead of Terraform's nested `role_based_authentication` / `key_based_authentication` lists: `role_based_auth` is the required mode selector.
- For Kinesis role-based auth, require `iam_role_arn`; for key-based auth, require `access_key_id` / `access_key`. Both come straight from the `schema.json` `allOf` branches.
- Do **not** reject the other mode's keys. The `allOf` branches only ever *add* requirements — neither schema forbids the opposite mode's fields — so an `excluded_if` pair would be stricter than the source of truth. S3 has the same four auth keys and does not exclude either, so adding it to one destination and not the other makes identical configs validate differently.
- The concrete cost of excluding: `iam_role_arn` is not a secret, so it survives an import round trip. A remote destination holding key-based auth plus a stale `iam_role_arn` would import to a spec the CLI immediately rejects.
## DEX-523 — Salesforce Destination Validation And Sources
<!-- ticket:DEX-523 -->
- Salesforce reuses the shared `single_line_100` pattern for its `^(.{1,100})$` fields rather than registering a destination-scoped near-duplicate: `required` supplies the non-empty half, so `required,dynamic_or_pattern=single_line_100` is exactly equivalent. This is the same call already recorded for Google Pub/Sub's `project_id` and LinkedIn Ads' conversion mappings.
- Salesforce destination definitions should keep the broad source-type set when no concrete CLI mapper limitation is present: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`, with cloud-only connection mode.

## DEX-525 — Slack Destination Sources
<!-- ticket:DEX-525 -->
- Slack destination definitions should keep the full mapped db-config/Terraform common source-type set, not the cloud-storage subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`.
- Slack supports cloud connection mode for all retained source types.
- Do not use S3/GCS/Kinesis source-type restrictions as the precedent for Slack; Slack is not a cloud-storage destination and follows broad-source precedents such as Marketo and Salesforce.

## DEX-677 — Confluent Cloud Destination Sources
<!-- ticket:DEX-677 -->
- Confluent Cloud should keep the broad upstream/db-config destination source-type set, not the cloud-storage subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`.
- Confluent Cloud supports cloud-only connection mode for all retained source types.
- Do not use S3/GCS/Kinesis/Google Pub/Sub source-type restrictions as the precedent for Confluent Cloud; although streaming/cloud-like, it follows broad non-storage precedents such as Marketo, Salesforce, Slack, and Facebook Conversions.
- Confluent Cloud's schema-backed consent category/purpose blocks are source-type-scoped only to the schema keys `android`, `ios`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`; exclude `android_kotlin` and `ios_swift` from those blocks even though they remain supported for the main destination and `consent_management`.

## DEX-515 — Postgres Destination Validation And Sources
<!-- ticket:DEX-515 -->
- Postgres should keep the broad mapped db-config source-type set, not the Snowflake/S3-style restricted subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `react_native`, `cloud_source`, `flutter`, `cordova`, and `shopify`.
- For Postgres object-storage auth validation, use explicit local selector booleans instead of exclusion tags when schema `anyOf` branches do not forbid stale opposite-mode fields.
- For Postgres S3 object storage, require `role_based_auth` when `bucket_provider` is `S3` and `use_rudder_storage` is false; require `iam_role_arn` when role-based auth is true, and require `access_key_id` / `access_key` when role-based auth is false.
- For Postgres Azure object storage, require `use_sas_tokens` when `bucket_provider` is `AZURE_BLOB` and `use_rudder_storage` is false; require `sas_token` when SAS-token auth is true, and require `account_key` when SAS-token auth is false.
- Do not reject stale opposite-mode S3/Azure auth fields for Postgres imports; preserving them matches existing S3/Kinesis import-compatibility precedent.

## DEX-493 — BigQuery Destination Config Surface
<!-- ticket:DEX-493 -->
- BigQuery local config keeps `exclude_window` flat and maps it to API key `excludeWindow`, rather than modeling it as a nested or provider-specific auth block.
- BigQuery includes db-config/defaultConfig-only keys `underscore_divide_numbers` and `allow_users_context_traits`, mapped mechanically to API keys `underscoreDivideNumbers` and `allowUsersContextTraits`.
- BigQuery should reject legacy consent category/purpose blocks `one_trust_cookie_categories` and `ketch_consent_purposes` as unknown config while still supporting common `consent_management`.
## DEX-520 — S3 Datalake Validation And Sources
<!-- ticket:DEX-520 -->
- S3 Datalake should keep the broad warehouse/datalake-style source-type set, not the cloud-storage subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `react_native`, `cloud_source`, `flutter`, `cordova`, and `shopify`, with cloud-only connection mode.
- S3 Datalake sync settings are flat local YAML keys `sync_frequency` and `sync_start_at` mapped directly to API keys `syncFrequency` and `syncStartAt`; do not mirror Terraform's nested local `sync` block for this CLI definition.
- S3 Datalake does not model `password`. It was carried only because db-config listed it as secret-only metadata; the revision-2 secrecy policy drops it, and schema/default config/Terraform never exposed it, so there is no local key, no property mapping, and no `SecretKeys` entry.
- S3 Datalake validation should use schema/db-config as the boundary for enums and named patterns: sync frequency accepts `5`, `10`, `15`, `30`, `60`, `180`, `360`, `720`, and `1440` rather than Terraform's narrower validator.

## DEX-690 — Redshift Validation And Sources
<!-- ticket:DEX-690 -->
- Redshift should keep the broad warehouse-style mapped db-config source-type set, not the older S3-like event-stream subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `react_native`, `cloud_source`, `flutter`, `cordova`, and `shopify`, with cloud connection mode for all retained source types.
- Redshift local sync config should use flat schema/API-aligned keys `sync_frequency`, `sync_start_at`, and `exclude_window.{start_time,end_time}`; do not add a legacy `sync.{frequency,start_at,exclude_window_start_time,exclude_window_end_time}` alias layer inside the definition.
- Existing old-shape Redshift specs with a top-level `sync` config block should fail closed as unknown-key input rather than being silently converted, because the destination converter/validator has no per-definition alias layer.

## DEX-882 — Redshift and Postgres SSH Local Config Shape
<!-- ticket:DEX-882 -->
- Redshift and Postgres keep `use_ssh` as the top-level SSH branch selector while grouping SSH member keys under local YAML `ssh.host`, `ssh.port`, `ssh.user`, and `ssh.public_key`.
- SSH grouping changes only the CLI local YAML shape: API payload keys remain the existing flat camelCase `sshHost`, `sshPort`, `sshUser`, and `sshPublicKey`, matching the Kafka grouping precedent.
- Existing flat local keys should not be aliased because destination config decoding is strict and DEX-882 treats the grouped local shape as an intentional spec change.
- All three destinations carrying SSH tunnel keys — Kafka, Redshift, Postgres — now use the same nested shape, so a future SSH-bearing destination has one precedent to follow rather than two.
- The selector stays top-level and the member keys group because `schema.json` declares all four only inside the `useSSH: true` branch; the per-destination pattern bounds are preserved as-is rather than unified.

## DEX-504 — Google Sheets Consent Config Surface
<!-- ticket:DEX-504 -->
- Google Sheets models shared `consent_management` only; legacy/schema include-key consent blocks `one_trust_cookie_categories` and `ketch_consent_purposes` are intentionally omitted for this onboarding to follow the task plan and current destination-definition tests that treat those blocks as unsupported outside definitions that explicitly model them.

## DEX-691 — Snowflake Validation And Sources
<!-- ticket:DEX-691 -->
- Snowflake intentionally keeps its existing narrowed `SourceTypes`/connection-mode surface during focused config-tag/schema-parity fixes; do not broaden it to warehouse precedents such as Postgres, Redshift, or BigQuery unless the task explicitly requires source-type metadata changes.
- Keep Snowflake `use_key_pair_auth` required because it is the top-level warehouse auth selector that drives deterministic `password` versus `private_key` validation.
- Allow Snowflake storage selector `use_sas_tokens` to be omitted; validation applies its `false` default (DEX-926), so an omitted selector requires `account_key` just as the backend does. `s3.role_based_auth` is required for AWS storage, so it declares no default even though `schema.json` has `true`.
- Keep Snowflake `bucket_name` on the shared `single_line_100` pattern; the field is shared across AWS and GCP storage, and provider-specific bucket-name regexes would over-restrict one side of that shared local config surface.
## DEX-509 — Kafka Destination Config Surface
<!-- ticket:DEX-509 -->
- Kafka Avro schema config uses local key `avro_schemas` and API key `avroSchemas`; treat Terraform's singular `avro_schema` / `avroSchema` mapping as stale for this field because integrations-config schema/UI/runtime surfaces use the plural key.
- Kafka `SecretKeys` follow the revision-2 secrecy policy: `password`, `host_name`, `ssh.user`, and `username`. Certificate/public-key material such as `ca_certificate` and `ssh.public_key` remains import/export visible.
- Kafka SASL validation follows the nested schema condition: require `sasl_type` and `username` only when both `ssl_enabled` and `use_sasl` are true; `password` remains optional, and `use_sasl: true` with `ssl_enabled: false` is accepted.
- Kafka models shared `consent_management` only; do not add legacy include-key consent blocks `one_trust_cookie_categories` or `ketch_consent_purposes` unless a future task explicitly changes the destination-definition policy.

## DEX-1088 — Kafka Static Versus Dynamic Pattern Validation
<!-- ticket:DEX-1088 -->
- Kafka `host_name`, `port`, `topic`, `username`, and `ssh.{host,port,user,public_key}` use plain `pattern=kafka_*` validation because their upstream schema properties expose only static regexes; accepting templates locally would make validation pass values that the backend rejects during apply.
- Kafka topic-mapping fields remain dynamic where their own upstream properties explicitly include a template alternative: `event_type_to_topic_map[].to` and `event_to_topic_map[].{from,to}` use `dynamic_or_pattern`.
- Decide template support per upstream property, not per destination or shared named regex; Kafka intentionally mixes static and template-capable fields.

## DEX-487 — ActiveCampaign Config Surface
<!-- ticket:DEX-487 -->
- ActiveCampaign models shared `consent_management` only; reject legacy include-key consent blocks `one_trust_cookie_categories` and `ketch_consent_purposes` as unknown config keys for this onboarding.
- ActiveCampaign `SecretKeys` follow db-config `secretKeys`: local `api_key` and `event_key` are write-only secrets, while `actid` remains import/export visible despite UI metadata marking it secret.
- ActiveCampaign API URL validation uses destination-local named pattern `active_campaign_api_url` with the schema URL allow regex adapted for CLI validation plus an RE2-compatible reject for `.ngrok.io`; templates/environment values remain accepted through the dynamic-pattern path.

## DEX-492 — Braze Validation And Sources
<!-- ticket:DEX-492 -->
- Braze destination definitions should keep the broad non-storage db-config/Terraform source-type set, not the cloud-storage subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`.
- Do not add custom cross-field requiredness for Braze `rest_api_key`, `app_key`, or platform API keys based on nested `connection_mode` values; the upstream schema uses broad `anyOf`/OR branches with `usePlatformSpecificApiKeys`, and mirroring that with validator tags is brittle and can over-restrict imports with backend/UI defaults.
- Braze validation should still enforce required `data_center`, enum/mode constraints, unknown-key rejection, and schema-derived key/event patterns, leaving mode-dependent requiredness to backend apply semantics when built-in tags cannot express it cleanly.
## DEX-494 — Customer.io Config Surface
<!-- ticket:DEX-494 -->
- Customer.io models shared `consent_management` only; legacy include-key blocks `one_trust_cookie_categories` and `ketch_consent_purposes` should remain unknown local config fields because the backend migrates those surfaces into `consentManagement` and drops the legacy keys.
- Customer.io `SecretKeys` should stay empty because db-config `secretKeys` is authoritative for CLI write-only secret handling; Terraform sensitivity alone should not make `api_key` a CLI secret placeholder field.
- Customer.io gated API-key paths are `sendPageNameInSDK.web`, `dataUseInApp.web`, `autoTrackDeviceAttributes.{android,ios}`, `backgroundQueueMinNumberOfTasks.android`, and `backgroundQueueSecondsDelay.android`; native-SDK source-type config is no longer modeled by CLI destination definitions.

## DEX-508 — Intercom Config Surface
<!-- ticket:DEX-508 -->
- Legacy Intercom keeps `connection_mode` as local config instead of treating it as metadata-only, because Intercom schema/db-config use source-specific connection-mode behavior and imports must preserve device/cloud mode state.
- Do not globally require Intercom `app_id` or `api_key`; credential requiredness depends on source-specific device/cloud modes and should remain backend/connect-time enforced rather than over-restricted with coarse CLI validation.
- Intercom models shared `consent_management` only; reject legacy include-key blocks `one_trust_cookie_categories` and `ketch_consent_purposes` even though upstream metadata mentions them, because current backend behavior migrates them into `consentManagement` and re-sending deprecated keys risks non-converging updates.
- Omit Terraform-only `collect_context` for Intercom because it is absent from the selected schema/db-config destination contract.
## DEX-497 — Facebook Pixel Config Surface
<!-- ticket:DEX-497 -->
- Facebook Pixel models `legacyConversionPixelId` in local YAML as `legacy_conversion_pixel_id.web[]` and maps it to API `legacyConversionPixelId.web[]`; do not use Terraform's flattened `legacyConversionPixelId.from` / `legacyConversionPixelId.to` artifact as the CLI shape.
- Facebook Pixel should model schema/db-config keys that Terraform does not map, including `limitedDataUSage` as `limited_data_usage`, `removeExternalId` as `remove_external_id`, `useUpdatedMapping` as `use_updated_mapping`, and `autoConfig.web` as `auto_config.web`.
- Keep `access_token` modeled because db-config lists API key `accessToken` in `defaultConfig` and `secretKeys`, but do not add a regex/required validation tag from UI or Terraform because `schema.json` omits `accessToken`.
- Facebook Pixel models shared `consent_management` only; legacy `one_trust_cookie_categories` and `ketch_consent_purposes` blocks should remain unknown unless a future task explicitly changes that destination-definition policy.

## DEX-702 — HubSpot Config Surface And Sources
<!-- ticket:DEX-702 -->
- HubSpot destination support uses CLI type `hs`; re-onboarding should follow the current schema/db-config surface without changing integrations-config or Terraform.
- HubSpot should keep the broad mapped db-config source-type set, not the older event-stream-only subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`.
- HubSpot models shared `consent_management` only; legacy include-key consent blocks `one_trust_cookie_categories` and `ketch_consent_purposes` should remain unsupported even if upstream schema/db-config still mention their API keys, because re-sending legacy consent keys can cause non-converging applies after backend migration to `consentManagement`.
- HubSpot local config should omit stale legacy auth fields `authorization_type` and `api_key`; current schema requires `accessToken` and `apiVersion`, so local YAML should model `access_token` as the only secret and require it with `api_version`.
- HubSpot `lookup_field` remains required only for `api_version: newApi`; native-SDK source-type config is no longer modeled by CLI destination definitions.

## DEX-518 — Qualtrics Config Surface
<!-- ticket:DEX-518 -->
- Qualtrics `project_id` is a required local config field and, under the revision-2 secrecy policy, a write-only secret, even though db-config `secretKeys` omits it.
- Qualtrics local `enable_generic_page_title.web` maps to API `enableGenericPageTitle.web`; do not use Terraform's flat `enable_generic_page_title` shape as the CLI YAML shape.
- Omit `connection_mode` from Qualtrics local config because `schema.json` does not declare `connectionMode`, even though db-config destination config lists it per source.

## DEX-719 — GCS Connection Mode Config Surface
<!-- ticket:DEX-719 -->
- GCS models schema-declared `connectionMode` as local YAML key `connection_mode` through the shared `common.ConnectionMode` / `common.ConnectionModeProperties(sourceTypes)` helpers.
- Keep GCS on the CLI-owned event-stream source set from DEX-499 with cloud-only connection modes; do not broaden GCS source ownership while adding `connection_mode`.
- GCS `connection_mode` validation should reject templates, empty strings, and non-cloud values via existing registered-definition connection-mode validation.
## DEX-512 — LinkedIn Ads Destination Naming And Validation
<!-- ticket:DEX-512 -->
- LinkedIn Ads uses canonical CLI type `linkedin_ads`, derived by lowercasing API type `LINKEDIN_ADS`, even though the integrations-config source directory is named `linkedIn_ads`.
- The LinkedIn Ads Go definition package uses `linkedinads`, keeping the package name idiomatic while preserving `linkedin_ads` as the CLI resource identity.
- For LinkedIn Ads, model `hash_data` as a required pointer boolean: upstream schema requires `hashData`, and pointer optionality preserves absent versus explicit `false` so validation can reject omission while accepting explicit false.
- Destination onboarding validation should follow upstream `schema.json` over Terraform-provider defaults; for `hash_data`, do not make the field optional solely because Terraform marks it optional with default `true`.
## DEX-527 — Snowpipe Streaming Key Handling
<!-- ticket:DEX-527 -->
- Snowpipe Streaming `private_key` accepts Terraform-compatible raw key bodies in local YAML; local-to-API conversion should wrap non-PEM values as `-----BEGIN PRIVATE KEY-----\n<raw>\n-----END PRIVATE KEY-----`.
- API-to-local conversion for Snowpipe Streaming `private_key` should return the API value unchanged so PEM payloads round-trip stably.
- Keep this behavior in a Snowpipe Streaming destination-local converter property rather than changing generic secret conversion or validation behavior.

## DEX-721 — Adjust And Facebook Conversions Default Corrections
<!-- ticket:DEX-721 -->
- Adjust should keep local config key `partner_params_keys` mapped to API `partnerParamsKeys`; do not rename it to Terraform's `partner_param_keys` spelling because that would break existing CLI YAML compatibility.
- Adjust should add schema-derived default metadata only for modeled `environment`; do not add/default a direct `event_filtering_option` local key because event filtering is represented through discriminator-derived event filter arrays.
- Facebook Conversions should add schema-derived top-level defaults for modeled optional fields `action_source`, `limited_data_usage`, `test_destination`, and `remove_external_id`.
- Facebook Conversions should leave required credentials (`dataset_id`, `access_token`), array/nested keys, and `test_event_code` without default tags, and avoid tightening existing `dynamic_or_oneof` validation in default-only changes.

## DEX-725 — Destination Connection Mode Config Surface
<!-- ticket:DEX-725 -->
- `bqstream`, `confluent_cloud`, and `googlesheets` model schema-declared `connectionMode` as local YAML key `connection_mode` through `common.ConnectionModeProperties(sourceTypes)`.
- Adding `connection_mode` to those destinations should not change their existing `SourceTypes` or `ConnectionModes`; it only exposes the config key for the already-supported modes.
- Event filtering always uses the nested local block `event_filtering.{whitelist,blacklist}` with `excluded_with` on both fields and a `Discriminator` deriving `eventFilteringOption` — never flat `event_filtering_*` local keys and never a user-set option field. When upstream scopes the keys per source type (iterable: `whitelistedEvents.web`, `eventFilteringOption.web`), keep the identical local block and express the scoping in the converters: `Gated` arrays with dotted API keys, Discriminator ungated (it has no local key; the lists it derives from carry the gate).
- Per-definition pattern registrations (`funcs.NewPattern` / `NewPatternWithReject`) live in an `init()` inside `definition.go`, not a separate `patterns.go` (adobe_analytics was the one outlier and was folded in).

## INT-7057 — Destination VersionInfo Wire Name
<!-- ticket:INT-7057 -->
- The lifecycle advisory's docs link is `migrationDocsUrl` on the wire, so `VersionInfo.MigrationDocsURL` carries `json:"migrationDocsUrl,omitempty"`. This supersedes the `migrationDocsURL` spelling first recorded under INT-6489, which has been corrected in place.
- Go's `encoding/json` matches field names case-insensitively, so the wrong tag still decodes and a round-trip test stays green. What breaks is the published contract: the generated OpenAPI advertises a key no producer emits. Confirm a wire name against the producer, not against a passing test.
- `VersionInfo` is response-only. `Create` and `Update` nil it on the copy they send, so a caller that reads a destination and hands it straight back never echoes the server's own advisory into a request body.

## DEX-490 — Amplitude Config Surface And Sources
<!-- ticket:DEX-490 -->
- Amplitude should keep the broad mapped analytics source set, not the cloud-storage/event-stream-owned subset: `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `amp`, `cloud`, `warehouse`, `react_native`, `flutter`, `cordova`, and `shopify`.
- Amplitude models shared `consent_management` only; legacy include-key consent blocks `one_trust_cookie_categories` and `ketch_consent_purposes` should remain unsupported even though Amplitude schema/db-config mention them, matching the current destination-definition policy for migrated consent management.
- Amplitude local config should include terraform-mapped web-only fields even when schema/db-config do not list them, including `device_id_from_url_param`, `force_https`, `track_gclid`, `track_referrer`, and `save_params_referrer_once_per_session`; keep those fields web-gated and avoid inventing validation beyond their boolean shape.
- Amplitude should model schema/db-config fields absent from Terraform mappings, including `enable_enhanced_user_operations`, using mechanical camelCase-to-snake_case local naming.
- Nested schema defaults (`sdkVersion.web`, `trackSessionEvents.web`, the `enable*AutoCapture.web` family) are declared with `default` tags on the nested struct fields, not a whole-object `default_json` tag; ApplyDefaults merges them only into a block the spec already carries, matching backend AJV `useDefaults` behavior where an absent parent object stays absent.

## DEX-731 — Apply/Destroy E2E Safety
<!-- ticket:DEX-731 -->
- Avoid full live apply/destroy E2E validation in non-disposable autonomous environments because those flows can mutate or destroy the configured RudderStack workspace.
- For sync-behavior changes without an explicitly disposable workspace, use compile-only E2E validation such as `go test ./cli/tests -run '^$'` as the safe substitute, alongside focused unit tests.

## DEX-732 — Removed Experimental Flag Coverage
<!-- ticket:DEX-732 -->
- When promoting an experimental flag to GA, keep an explicit negative config test for the removed flag name when there is precedent, as with the existing DataGraph removed-flag test.
- For destination support GA, the removed destination-support flag name should be asserted as an invalid experimental option rather than only deleting its positive env-name table case, guarding against accidental flag reintroduction.

## DEX-730 — Amplitude Source Scope
<!-- ticket:DEX-730 -->
- Amplitude drops `amp`, `warehouse` and `shopify` from `SourceTypes` and `ConnectionModes` rather than keeping them and narrowing `connection_mode` separately. Dropping them narrows source-scoped blocks such as `connection_mode` and `consent_management` with no new metadata field.
- A destination whose only source type is unreachable stays unverified and is documented in place (`customerio_audience`), rather than being dropped to an empty source set.

## DEX-745 — Bing Ads Offline Conversions Config Surface
<!-- ticket:DEX-745 -->
- Bing Ads Offline Conversions local config is `rudder_account_id`, `customer_account_id`, `customer_id`, `is_hash_required` with default `false`, `connection_mode`, and shared `consent_management`; legacy `one_trust_cookie_categories` and `ketch_consent_purposes` remain unmodelled and unknown.
- Use a destination-local named pattern for numeric Bing Ads IDs because no existing production named pattern enforces digits-only; schema patterns for `customerAccountId` and `customerId` reduce to `^[0-9]+$`, with template support expressed by the `dynamic_or_pattern` validation tag.
- Keep Bing Ads Offline Conversions as an unverified warehouse-only destination, alongside `customerio_audience`, rather than broadening it to event-stream source types or treating placeholder account IDs as valid live fixtures.

## DEX-747 — Google Ads Offline Conversions Validation
<!-- ticket:DEX-747 -->
- For `events_to_offline_conversions_type_mapping[].to`, follow integrations-config `schema.json` over Terraform: the property is optional and the schema enum includes an empty string, so use `omitempty,oneof=click call store` to allow omitted/empty values while rejecting unknown non-empty values.
- Google Ads Offline Conversions pattern-validated single-line fields should use shared `dynamic_or_pattern=single_line_100` for schema constraints like `^(.{0,100})$` or `^(.{1,100})$`; do not add a destination-local reject just to block `env.*` literals, because that would be stricter than existing broad single-line destination fields.

## DEX-808 — Removed Experimental Flag Coverage
<!-- ticket:DEX-808 -->
- `accountSupport` should be asserted as an invalid experimental option in `cli/internal/config/experimental_test.go`, following the existing `dataGraph` / `localTyper` removed-flag precedent, so the flag cannot be silently reintroduced.

## DEX-812 — Kafka SSH Local Config Shape
<!-- ticket:DEX-812 -->
- Kafka keeps `use_ssh` as the top-level SSH branch selector while grouping the four SSH member keys under `ssh.host`, `ssh.port`, `ssh.user`, and `ssh.public_key` in local YAML.
- The nested SSH key names intentionally drop the redundant `ssh_` prefix inside the `ssh` block; there is no Terraform mapping precedent for Kafka SSH keys, so the shape is a CLI ergonomics convention rather than a Terraform parity rule.
- Of the Kafka SSH keys only `ssh.user` is a CLI secret (revision-2 secrecy policy); `ssh.host`, `ssh.port`, and `ssh.public_key` stay import/export visible.

## DEX-852 — Missing Destination Connection Mode Config Surface
<!-- ticket:DEX-852 -->
- `adj`, `firebase`, `linkedin_insight_tag`, `posthog`, and `qualtrics` expose `connection_mode` in CLI local config through the shared connection-mode property pattern, without changing their existing `SourceTypes` or `ConnectionModes` metadata.
- Device-only destinations in this set (`firebase`, `linkedin_insight_tag`, and `qualtrics`) should explicitly model `connection_mode` so later removal of `use_native_sdk` cannot make them resolve as cloud by default.
- This supersedes earlier Qualtrics guidance from DEX-518 that omitted `connection_mode` because schema metadata did not declare it; DEX-852 intentionally adds the missing config surface for the post-`use_native_sdk` path.

## DEX-848 — Destination Native SDK Config Removal

- Destination definitions should reject the removed native-SDK source-type config block as an unknown key; keep `SourceTypeConfigKeys()` limited to `connection_mode`.
- For this removal, treat the broad `useNativeSDK` grep gate as authoritative: remove similarly prefixed destination-definition settings such as GA4's `use_native_sdk_to_send` / `useNativeSDKToSend` unless a future task explicitly reintroduces a separately named schema-backed field.

## DEX-881 — Postgres Storage Grouping

- Postgres object-storage local YAML groups provider-specific keys under `s3`, `gcs`, `azure`, and `minio` blocks while preserving the flat upstream API payload shape.
- Use `s3` rather than `aws` for the AWS-backed block because Postgres' selector value is `bucket_provider: S3`, task examples use `s3.role_based_auth`, and Snowflake already uses an `s3` local block for similar storage settings.
- Preserve MinIO as its own nested local block (`minio.end_point`, `minio.secret_access_key`, `minio.use_ssl`) rather than leaving those keys flat.
- Group only keys `schema.json` declares in exactly one `bucketProvider` branch. `bucket_name` (S3/GCS/MinIO) and `access_key_id` (S3/MinIO) are declared in several, so they stay top-level: the API carries one flat key for each, and routing it into a provider block would need a conditional that leaves a stale value from a third provider nowhere to land. Same rule as Snowflake.

## DEX-926 — Destination Validation Applies Defaults
<!-- ticket:DEX-926 -->
- `RegisteredDefinition.ValidateConfig` applies the definition's declared defaults before validating, so it checks the config apply sends. A default can satisfy a conditional requirement (Redshift `use_serverless`, Snowflake `cloud_provider`) or trigger one (Redshift `role_based_auth` requires `iam_role_arn`, Snowflake `azure.use_sas_tokens` requires `azure.account_key`).
- Do not make a key `required` so that validation sees a value; declare its schema default instead. Nested defaults still fill only a block the spec carries, so a key inside an omitted block stays absent during validation too.
- A key that stays required declares no default, even when `schema.json` has one: a default would fill in before validation and switch the requirement off. Registration rejects this only for a bare `required` tag, not for custom required checks. Redshift `use_iam_for_auth`, Snowflake `use_key_pair_auth` and Snowflake `s3.role_based_auth` stay required on purpose.
- Customer.io `api_version` defaults to `v2`, matching integrations-config #2705, so a spec that omits it requires `user_id_identifier_type`.

## RUD-3185 — Customer.io Device-Mode V2 Validation

- Customer.io device-mode-v2 requiredness counts only an explicit `sdk_version.web: v2`. The nested `v2` default fills only an `sdk_version` block the spec carries, so an omitted block is sent absent, and upstream's `allOf` conditionals and the web SDK both read an absent version as v1. Treating it as `v2` during validation rejects existing web device-mode destinations that upstream accepts.
- Attach the conditional `write_key` requirement to the top-level `WriteKey` pointer and register it with `CallEvenIfNull`; validating only nested `write_key.web` cannot catch a completely omitted `write_key` block.
- Customer.io `write_key.web` uses plain `pattern=single_line_100`: upstream's pattern has no template branch, so a template is judged as a literal and gets no length exemption.

## DEX-1079 — Destination Envelope Required Numbers Are Pointers
<!-- ticket:DEX-1079 -->
- `DestinationSpec.DefinitionVersion` (`cli/internal/providers/destination/model.go`) is `*int64` with `validate:"required"`. go-playground's `required` rejects a plain number's zero value, so as an `int64` an explicit `definition_version: 0` reported `'definition_version' is required` and never reached the `version not valid for destination type '<type>'; valid versions: <n>` check in `specSyntaxValidRule.Validate`. As a pointer, `required` fails only on an absent or `null` key.
- Registration's rejection of a required non-pointer number covers definition config structs only; nothing checks the `DestinationSpec` envelope, so a new required number or bool there must be made a pointer by hand.
- Rejected alternative: keep `int64`, drop the tag, and check the raw key in `specSyntaxValidRule.Validate`. It duplicates the shared `'<field>' is required` message by hand, and re-adding the tag later would report the error twice.

## DEX-1081 — Decode Error Messages Read The Type Off The Model
<!-- ticket:DEX-1081 -->
- mapstructure v2.5.0 types only scalar and map mismatches (`*mapstructure.UnconvertibleTypeError`, whose `Expected` holds the target). Slice and struct mismatches are plain text (`source data must be an array or slice, got string`, `expected a map or struct, got "string"`). So `decodeErrorMessage` (`cli/internal/providers/destination/definitions/validator.go`) finds the expected type by walking the root struct along the decode path (`typeAt`: struct fields by mapstructure tag, then map values and list items), and never parses error text.
- Rejected alternatives: rETL's `'<field>' is not valid: <reason>` (`cli/internal/providers/retl/rules/connection/connection_spec_valid.go`) still prints Go types such as `map[string]interface {}` and `common.ConsentManagement`. Matching mapstructure's message text has no precedent in the repo and breaks silently on a library upgrade. A decode hook that raises typed errors would re-implement mapstructure's conversion rules.

## INT-7760 — Zendesk OAuth V2 Config Boundary

- Zendesk v2 requires local `rudder_account_id` (API `rudderAccountId`) as a literal account reference, following the account-linked destination convention. Do not carry v1 `email`, `api_token`, or `domain` into v2, and do not treat the stale db-config `apiToken` entry as a v2 secret.
- Keep the other Zendesk settings in v2: `source_name`, `create_users_as_verified`, `send_group_calls_without_user_id`, `remove_users_from_organization`, `search_by_external_id`, shared `consent_management`, and `connection_mode`, retaining their v1 defaults. The v2 schema is the source of truth. Terraform's `rudderstack_destination_zendesk_v2` resource (rudderlabs/terraform-provider-rudderstack#367) maps the same v2 keys. Legacy consent blocks are excluded because the backend rewrites them.
