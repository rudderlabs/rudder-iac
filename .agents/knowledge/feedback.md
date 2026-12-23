# Feedback

> Durable human direction, corrections, and review guidance.
> Append-only. Agent-authored sections may optionally carry an HTML-comment tag
> identifying the writer/PR/run; human-authored sections are conventionally left
> untouched by automated runs.

## RUD-2963 — Optional Feature Predicate Naming
<!-- ticket:RUD-2963 -->
- Use `APIError.FeatureFlagNotEnabled()` as the public predicate name when detecting either recognized HTTP 403 feature/flag-disabled response; keep client callers and tests consistent with that name.
- Describe the two recognized API message prefixes neutrally, without assigning lifecycle labels such as legacy or GA to either one.

## DEX-608 — Destination Unverified Gate Documentation
<!-- ticket:DEX-608 -->
- When documenting or commenting on destination E2E unverified gating, do not describe HTTP as the only remaining unverified destination; the unverified registry can include multiple definitions such as `rs` and `salesforce`, while S3, HTTP, and Attentive Tag are verified/native.

## DEX-661 — Destination Empty Secret Export
<!-- ticket:DEX-661 -->
- Destination export should drop secret config keys before masking when the API returns the secret key with either null or an empty string value, so those keys do not become generated variable placeholders in imported YAML.

## DEX-499 — GCS Destination Gate Correction
<!-- ticket:DEX-499 -->
- Register the CLI `gcs` destination only under `ExperimentalFlags.UnverifiedDestinations`, not as a verified/native destination available unconditionally.
- Keep `s3` as the verified destination registered unconditionally; reviewer guidance explicitly corrected GCS to the unverified gate.
- Every newly onboarded destination starts under the unverified gate; promotion to verified is a separate, deliberate change after live verification.

## DEX-731 — Experimental Flag Promotion Review Guidance
<!-- ticket:DEX-731 -->
- In `docs/experimental-flags.md`, examples under "Adding a New Experimental Flag" should use placeholder flag names such as `YourNewFeature` instead of real experimental flags, so future flag promotions do not require guide rewrites.
- When removing an experimental guard around a code path that consumes configuration, check whether invalid existing user config becomes active. `concurrency.syncer < 1` was inert for users who never enabled `concurrentSyncs` (the flag gated whether `WithConcurrency` was applied at all), so GA clamps it to 1 in `config.GetConfig` rather than erroring — turning a previously ignored value into a hard failure is a breaking change for those configs. Users who had enabled the flag were already refused by `WithConcurrency`; clamping trades their loud error for a quiet default, which is the deliberate cost of not breaking anyone on upgrade.
- Normalise such values once at config load, not in each command: copying the guard into `apply` and `destroy` duplicated validation `syncer.WithConcurrency` already performs and would drift on the third caller.

## DEX-732 — Experimental Flag Promotion Scope
<!-- ticket:DEX-732 -->
- When promoting or deleting an experimental flag, search and update hidden active contributor docs/runbooks as well as code and workflows; stale `.claude/skills/...` or `.agents/knowledge/...` guidance can keep instructing contributors to use removed config fields or env vars.
- Keep experimental-flag promotion PRs narrowly scoped: do not bundle opportunistic E2E fixture or snapshot remediation, and split invalid live API fixture fixes such as provisioning real upstream IDs into separate tickets/PRs.

## DEX-733 — Experimental Flag Promotion Cleanup
<!-- ticket:DEX-733 -->
- When promoting or deleting an experimental flag, update durable repo guidance that references the removed flag or environment variable so future work does not follow inert configuration advice.

## DEX-735 — Keep Unrelated Live Fixture Fixes Separate
<!-- ticket:DEX-735 -->
- Do not bundle live destination E2E fixture/snapshot changes into unrelated PRs; plan-rendering or other focused changes should leave destination fixture failures for a dedicated ticket/PR.
- If a live backend fixture fails, decide whether to drop a field or seed backend data in a destination-focused change with destination-reviewer visibility.

## DEX-728 — Experimental Flag Removal Regression Coverage
<!-- ticket:DEX-728 -->
- When deleting an experimental flag from `cli/internal/config.ExperimentalConfig`, add a removal regression test in `cli/internal/config/experimental_test.go` similar to `TestIsValidExperimentalFlag_DataGraphRemoved`: build the removed flag string by concatenation so the full deleted flag literal is not present in source, and assert `IsValidExperimentalFlag` returns false so deleted flags cannot silently reappear in `experimental list` or telemetry.
- Do not remove useful `TestGetEnvironmentVariableName` table coverage solely because the input no longer corresponds to a live `ExperimentalConfig` flag; `GetEnvironmentVariableName` is a pure string transform, so keep a single-token lowercase input case to cover the no-substitution branch.

## DEX-771 — HTTP Verified Destination Gate
<!-- ticket:DEX-771 -->
- HTTP has completed QA verification and should be documented as verified/native: `type: http` must be available with `RUDDERSTACK_X_DESTINATION_SUPPORT` alone, without `RUDDERSTACK_X_UNVERIFIED_DESTINATIONS`.
- Do not cite HTTP as an unverified fixture in E2E gate comments or skip messages; retain the unverified flag only for remaining unverified fixtures such as `attentive_tag`, `rs`, and `salesforce`.

## DEX-753 — Attentive Tag Promotion Scope
<!-- ticket:DEX-753 -->
- Keep Attentive Tag verified-destination promotion branches scoped to the registry-gating change only; do not bundle unrelated shared live-backend/catalog E2E tolerance work into the same PR.
- Treat transient live-backend or shared-catalog E2E failures as retry/manual-CI issues for this promotion; durable fixes for stale shared E2E workspace resources belong in their own PR.
- Before continuing work on a force-pushed Attentive Tag promotion PR, align with the exact remote PR head rather than merging from an old local checkout so reset workaround commits are not resurrected.

## RUD-3474 — Regional Routing Review Boundaries

- Keep `cli/internal/app/dependencies.go` dependency construction free of network requests: discover and cache the authenticated workspace on the shared client's first API request, so commands can complete local validation before API I/O and reuse the workspace result.
- Do not pass production `RUDDERSTACK_ACCESS_TOKEN` or `RUDDERSTACK_API_URL` to `make test` in `.github/workflows/test-with-coverage.yml`.
- In the apply workspace banner, retain the path of a custom API base URL to distinguish gateways, but omit URL userinfo, query, and fragment to avoid exposing credentials or other sensitive data.

## INT-7760 — Zendesk V2 Review Boundaries

- Follow the existing multi-version documentation convention: list `zendesk` once in the destination type table without inline version annotations, then explain `definition_version: 2` separately. Keep shared specdocs wording latest-version-only and preserve the `(vN)` verification suffix instead of adding Zendesk-specific introductory prose.
- Zendesk v2 is GA on the backend; do not claim a workspace entitlement such as `AMP_enable-zendesk-v2-destination` is required. Its CLI definition remains unverified until onboarding verification is completed; backend availability and CLI verification are distinct.
- Keep `specSecretKeys` destination-agnostic: use the resolved definition's `SecretKeys`/`JSONPathSecretKeys`, and fall back to `typeSecretKeys` only if the version cannot be resolved. Do not special-case rejected Zendesk v2 legacy credentials; other multi-version destinations rely on this behavior.
- In the definitions README, do not describe all unverified destination types as version 1: Zendesk's unverified definition is v2 while its v1 is verified. Separate the default unverified-v1 explanation from multi-version types such as Zendesk and Customer.io Audience.
- For a new version of an existing destination, follow the Customer.io Audience layout: add `definition_vN.go` and `definition_vN_test.go` to the existing type's definition package, share source types and connection modes, document version differences in its existing README, and test registry gating per `(type, version)`. Register the new version independently as unverified; when destination docs omit a version, prefer the latest verified version, falling back to latest only when none is verified, so the default example is usable without an unverified gate.
