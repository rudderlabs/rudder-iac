# rudder-cli

## Table of Contents

- [Installation](#installation)
  - [Install script](#install-script)
  - [Manual download](#manual-download)
    - [MacOS](#macos)
      - [Apple Silicon](#apple-silicon)
      - [Intel-based](#intel-based)
    - [Linux](#linux)
  - [Docker](#docker)
  - [Build from Source](#build-from-source)
- [Telemetry](#telemetry)

## Installation

### Install script

On macOS and Linux, this command installs the latest release:

```sh
curl -fsSL https://github.com/rudderlabs/rudder-iac/releases/latest/download/install.sh | sh
```

Each release from 0.29.0 on has its own copy of the script, which installs that release:

```sh
curl -fsSL https://github.com/rudderlabs/rudder-iac/releases/download/v0.29.0/install.sh | sh
```

For about five minutes after a new release is published, its files are still uploading and the first command fails with a 404. Run it again after that.

The script picks the release archive for your OS and CPU, checks it against the release's checksums file, and installs `rudder-cli` into `~/.local/bin` without `sudo`. It runs the new binary once before it replaces anything, so a release that cannot run on your system leaves an existing `rudder-cli` in place. If that directory is not on your `PATH`, the script prints the line to add to your shell profile. If another `rudder-cli` comes earlier on your `PATH`, such as one that the manual steps below put in `/usr/local/bin`, the script names the copy that runs and prints the same line, which puts the new one first.

Set these variables on the `sh` side of the pipe to change the defaults:

- `RUDDER_CLI_VERSION` installs a specific release, such as `0.27.0` or `v0.27.0`, including releases from before 0.29.0. The default is the release the script belongs to, which for the first command above is the latest.
- `RUDDER_CLI_INSTALL_DIR` installs into a different directory.

```sh
curl -fsSL https://github.com/rudderlabs/rudder-iac/releases/latest/download/install.sh | RUDDER_CLI_VERSION=0.27.0 RUDDER_CLI_INSTALL_DIR="$HOME/bin" sh
```

The script does not support Windows. Download the `.zip` for your CPU from the [latest release](https://github.com/rudderlabs/rudder-iac/releases/latest) instead.

### Manual download

Each release also publishes the archives directly. Download the one for your platform and move the binary onto your `PATH`.

#### MacOS

##### Apple Silicon

```sh
curl -L https://github.com/rudderlabs/rudder-iac/releases/latest/download/rudder-cli_Darwin_arm64.tar.gz | tar -xz rudder-cli
sudo mv rudder-cli /usr/local/bin/
```

##### Intel-based

```sh
curl -L https://github.com/rudderlabs/rudder-iac/releases/latest/download/rudder-cli_Darwin_x86_64.tar.gz | tar -xz rudder-cli
sudo mv rudder-cli /usr/local/bin/
```

#### Linux

```sh
curl -L https://github.com/rudderlabs/rudder-iac/releases/latest/download/rudder-cli_Linux_x86_64.tar.gz | tar -xz rudder-cli
sudo mv rudder-cli /usr/local/bin/
```

### Docker

You can run the CLI directly using Docker:

```sh
docker run rudderlabs/rudder-cli
```

If you need to persist your configuration, or provide an external configuration file, you can mount your local config directory into the container. Assuming your config directory is located at `~/.rudder`, you can run the following command:

```sh
docker run -v ~/.rudder:/.rudder rudderlabs/rudder-cli
```

To run commands with local catalog files, mount your local catalog directory and use the `-l` flag. For example:

```sh
docker run -v ~/.rudder:/.rudder -v ~/my-catalog:/catalog rudderlabs/rudder-cli tp apply --dry-run -l /catalog
```

This will use the access token from your local configuration file, and the catalog files from the `/catalog` directory. Alternatively, you can use the `RUDDERSTACK_ACCESS_TOKEN` environment variable to provide the access token:

```sh
docker run -v ~/my-catalog:/catalog -e RUDDERSTACK_ACCESS_TOKEN=your-access-token rudderlabs/rudder-cli tp apply --dry-run -l /catalog
```

### Build from Source

To build the `rudder-cli` from source, you need to have Go installed. Then, run the following commands:

```sh
git clone https://github.com/rudderlabs/rudder-iac.git
cd rudder-iac
make build
sudo mv bin/rudder-cli /usr/local/bin/
```

To build the Docker image locally:

```sh
make docker-build
```

## Telemetry

`rudder-cli` collects usage data to help us understand how the CLI is used and where it fails. Telemetry is on by default, and the CLI tells you so the first time it runs.

The installation id stays the same until you delete `~/.rudder/config.json`, so it links your runs together. The IP address that sends the data or the installation id can each identify you, so treat the data as personal.

### What we collect

- The command you run, the flags you pass, and whether the command failed.
- For a failed command, a failure class: `validation`, `auth`, `conflict`, `upstream` or `other`. When the project's specs fail validation, also the ids of the rules that failed, such as `project/duplicate-urn`. The rule's message, and the file and resource it is about, are not collected.
- Who ran the command: `human`, `agent`, `ci`, or `unknown` when there is no terminal, coding agent or CI service to tell by.
- A session id, which groups the commands you run close together. It is random, and a gap of 30 minutes without a command starts a new one, as do `auth login` and `auth logout`.
- The same session id in the `X-Rudder-Client-Session-Id` header of every API request. The RudderStack API knows your user, organization and workspace from your access token, and records the session id next to them. That is how your CLI events are matched to your account: the CLI itself never sends a user id or an email. With telemetry off, the header is not sent.
- A project id, which groups the commands you run against one project. It is a keyed hash of the git checkout you run in, or of the working directory outside a checkout. The key is random, kept in `~/.rudder/telemetry.json`, and never sent, so the id cannot be turned back into a path. No file path, and no `--location` value, is collected.
- The IP address of your machine. Every event reaches RudderStack with it, and RudderStack stores it.
- The CLI version and a random installation id, kept in `~/.rudder/config.json`.
- The CI service the CLI runs in, if any.
- The coding agent running the CLI, such as Claude Code or Cursor, and the agent skill it follows, if any. API requests also name these two in their `User-Agent` header.
- Your RudderStack workspace id, on commands that sign in to RudderStack. This associates your CLI usage with your workspace.

### What we don't collect

- The contents of your spec files
- Your access token
- The values in your variable files, or any other secret
- Any file path, including the value you pass to `--location`
- Error messages, resource names such as a model's local id, and workspace names

The CLI drops any property that is not on its list of collected fields (`cli/internal/cmd/telemetry/fields.go`), and a test fails when a command passes one that is not on the list.

### Opting out

```sh
rudder-cli telemetry disable
```

You can also set `RUDDERSTACK_CLI_TELEMETRY_DISABLED=true` or [`DO_NOT_TRACK=1`](https://donottrack.sh/) in the environment. Check the current setting with `rudder-cli telemetry status`.

Binaries built without a telemetry write key, which includes builds from source, send no usage events and do not show the first-run notice.
