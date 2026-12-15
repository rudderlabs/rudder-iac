# Rudder CLI End-to-End (E2E) Tests

The E2E suite provides high confidence that changes to `rudder-iac` do not introduce regressions. It reproduces real-world CLI interactions against the data catalog and verifies that both the upstream resources and the CLI-managed state match committed snapshots.

## Overview

1. **Binary build (TestMain)** – Before the tests run, `TestMain` compiles the current source and places the resulting binary in a temporary directory. All E2E tests invoke this binary.
2. **Scenario data** – Test inputs live under `cli/tests/testdata/`:
   • `create/` contains the initial YAML definitions to apply.
   • `update/` contains subsequent modifications for the same resources.
3. **Apply flow** – For each scenario the tests run `rudder-cli tp apply` twice—once with `create/`, once with `update/`—and capture:
   • The **state file** returned by the CLI.
   • The **upstream resource payloads** fetched via the public API.
4. **Snapshot assertion** – Captured state and payloads are compared to the JSON snapshots in `cli/tests/testdata/expected/`. If they diverge, a unified diff is printed.

## Running the Suite

Make targets:

| Target          | Description             |
|-----------------|-------------------------|
| `make test`     | Unit tests only         |
| `make test-e2e` | E2E tests only          |
| `make test-all` | Unit + E2E tests        |
| `make test-e2e-ui` | Browser tests of the `sources listen` review page |

> [!WARNING]
> Every live suite here opens by destroying every managed resource in the
> workspace its token reaches. Point it only at a workspace you are willing to
> lose.

Prerequisites:

1. Export `RUDDERSTACK_ACCESS_TOKEN` for a disposable workspace.
   When unset, the tests fall back to the token in `~/.rudder/config.json`,
   which is whatever workspace you last signed into.
2. Export `RUDDER_E2E_ALLOW_DESTRUCTIVE=1`, or run `make test-e2e`, which sets
   it. Without it `cli/tests` refuses to run, so `go test ./...` from the repo
   root and an IDE's run-package button cannot destroy anything.
3. Ensure your machine can reach the Control Plane.

`TestMain` asks the control plane which workspace the token belongs to and
refuses outright when the answer is a `PRODUCTION` workspace, whatever
`RUDDER_E2E_ALLOW_DESTRUCTIVE` is set to. It also refuses when a token is
configured but its workspace cannot be read, because then there is no telling
what the run would delete. The workspace name, ID and environment are printed on
every run that passes the gate.

During execution a detailed log is written to `$HOME/.rudder/cli.log` (log level **DEBUG**).

## Review page tests

`cli/tests/e2e-ui/` holds Playwright tests of the page that `sources listen` serves at `/_dev/ui/`. Each test starts its own listener from the built binary, so the tests need no workspace and no token. They need Node 20 or later. `make test-e2e-ui` builds the binary, installs Chromium and runs them. Set `SHOTS_DIR` to a folder to also save the review screenshots.

## Snapshot Verification

Two snapshot levels are asserted:

1. **CLI state** – `expected/state/`
2. **Upstream resources** – `expected/upstream/`

Each managed resource is stored as a separate JSON file named after its URN, for example `event_product_viewed_1`.

### Dynamic fields

Fields such as `id`, `createdAt`, and `updatedAt` change on every run. The comparator maintains an ignore list of JSON paths so these values do not cause false positives.

## Debugging Failures

1. Inspect the test failure message—it identifies the mismatching resource and shows a diff.
2. Review `cli.log` to trace the executed CLI commands and API calls.
3. Resources are left upstream after the run, allowing manual inspection in the test account.

## Adding or Updating Scenarios

1. Place new or updated YAML files in `cli/tests/testdata/{create|update}/`.
2. Run `rudder-cli tp apply` manually to generate the state.
3. Fetch the upstream JSON using `https://<CONTROL_PLANE>/v2/cli/catalog/state` manually (or the helpers in `cli/tests/helpers`).
4. Fetch the upstream resource JSON based on the `id` of the resource and public endpoint to view the entity.
4. Copy the JSON into `expected/state/` and `expected/upstream/`, following the URN-based filename convention.
5. Commit the snapshots and run `make test-e2e`.

---

Happy testing! 🚀
