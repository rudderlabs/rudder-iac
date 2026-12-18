# Customer.io (`customerio`)

Customer.io is a messaging and marketing automation destination. RudderStack sends events to Customer.io's APIs from its servers, or through Customer.io's own SDKs in device mode on web, Android, and iOS.

In a Customer.io destination spec:

- `type: customerio`
- `definition_version: 1`

## Sample configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: customerio-prod
spec:
  id: customerio-prod
  display_name: Customer.io Production
  type: customerio
  definition_version: 1
  enabled: true
  config:
    site_id: "{{ .CUSTOMERIO_SITE_ID }}"
    api_key: "{{ .CUSTOMERIO_API_KEY }}"
    datacenter: US
    api_version: v2
    user_id_identifier_type: id
    device_token_event_name: Device Token Registered

    sdk_version:
      web: v2
    write_key:
      web: "{{ .CUSTOMERIO_WRITE_KEY }}"
    anonymous_in_app:
      web: false
    send_page_name_in_sdk:
      web: true
    auto_track_device_attributes:
      android: true
      ios: true
    background_queue_min_number_of_tasks:
      android: "10"
    background_queue_seconds_delay:
      android: "30"

    connection_mode:
      web: device
      android: device
      cloud: cloud
    consent_management:
      web:
        - provider: oneTrust
          consents:
            - marketing
```

The above example sends server-side events through the v2 API, and connects web and Android sources in `device` mode, where the SDK settings apply. Web loads the v2 JavaScript client, so it needs `write_key` — see [Key dependencies](#key-dependencies).

## Config keys

`config` accepts only the keys listed below. The [shared config key rules](../README.md#config-key-rules) cover unknown keys, defaults, and immutability.

### Key dependencies

Which credentials Customer.io needs depends on the modes your sources connect in, and on the web SDK version. Rudder CLI enforces each requirement below.

| Key | Required when |
| :-----| :-----|
| `api_key` | Always, unless `web` is the only source type and connects in `device` mode, or `rudder_account_id` is set. Also checked per connection — see [Connect a source](#connect-a-source). |
| `site_id` | Always, unless `web` is the only source type and connects in `device` mode with `sdk_version.web` set to `v2`, or `rudder_account_id` is set. Also checked per connection. |
| `datacenter` | Always, unless `rudder_account_id` is set |
| `write_key` | `connection_mode.web` is `device` and `sdk_version.web` is `v2` |
| `user_id_identifier_type` | `api_version` is `v2`, including when it's omitted |

> [!WARNING]
> Write `sdk_version` out to use the v2 web client. When the block is omitted, nothing fills it in — the destination is stored without a version, which Customer.io's web SDK and the API's checks both read as `v1`. The `v2` default applies only inside an `sdk_version` block you write.

### Connection

#### `rudder_account_id` — string

The Customer.io account that holds this destination's credentials, instead of `site_id`, `api_key` and `datacenter`. See [Linked account](#linked-account).

- Write `"#account:<id>"` to name an account spec in the project, or the account's ID.
- When it's set, `site_id`, `api_key` and `datacenter` aren't required. `api_key` is the account's secret, so it isn't allowed beside it: validation reports `'api_key' cannot be set beside 'rudder_account_id'`. `site_id` and `datacenter` are allowed.

#### `site_id` — string, required, secret

Your Customer.io site ID.

- Required unless `web` is the only source type and connects in `device` mode with `sdk_version.web` set to `v2`, or `rudder_account_id` is set. See [Key dependencies](#key-dependencies).
- At most 100 characters, and must not contain line breaks.
- A `{{ path || fallback }}` template is accepted in place of a literal.

#### `api_key` — string, required, secret

Your Customer.io Tracking API key, paired with `site_id`.

- Required unless `web` is the only source type and connects in `device` mode, or `rudder_account_id` is set.
- At most 100 characters, and must not contain line breaks.
- A `{{ path || fallback }}` template is accepted in place of a literal.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `datacenter` — string, required

Region of your Customer.io account.

- `US` or `EU`.
- The dashboard defaults this field to `US`. Rudder CLI requires it explicitly, unless `rudder_account_id` is set.
- A spec that omits this key fails validation.

#### `device_token_event_name` — string

Name of the event your app fires right after it sets the device token, so RudderStack can send the token to Customer.io immediately. Applies in both modes.

- At most 100 characters, and must not contain line breaks.
- A `{{ path || fallback }}` template is accepted in place of a literal.

### Cloud mode

These keys apply to events sent in `cloud` mode. They have no effect on device-mode delivery.

#### `api_version` — string, default `v2`

Customer.io API that delivers cloud-mode events.

- `v2` — Customer.io's unified batch API. Needs `user_id_identifier_type`.
- `v1` — Customer.io's per-endpoint APIs.
- Omitting this key is the same as setting `v2`.

#### `user_id_identifier_type` — string, required

Customer.io identifier that receives the RudderStack `userId`.

- Required when `api_version` is `v2` — including when you omit `api_version`, since `v2` is the default. Leave it unset only with `v1`.
- One of `id`, `email`, `phone`, or `cio_id`. With `phone`, the value must read as E.164 — for example `+15551234567`.

> [!WARNING]
> `userId` is sent as this identifier for every event, with no fallback — choose `id` and send an email address, and it's sent as an ID. A wrong choice attaches events to the wrong profiles or creates new ones, and that can't be reversed. With `v2`, events without a `userId` fail.

### Device mode

These keys configure Customer.io's SDKs, so they apply only to sources connected in `device` mode. Each is keyed by the source type it applies to.

#### `sdk_version` — object

Customer.io JavaScript client that web device mode loads. `v1` loads the legacy snippet and uses `site_id`. `v2` loads the Data Pipelines JavaScript client and needs `write_key`. Switching an existing destination to `v2` changes where your web events land.

- `web` — `v1` or `v2`. Defaults to `v2`, but only inside an `sdk_version` block you write — an omitted block is read as `v1`.
- Applies when `connection_mode.web` is `device`.

```yaml
sdk_version:
  web: v2
```

#### `write_key` — object

Write key of your Customer.io Data Pipelines JavaScript source. On `v2`, web events go to this source instead of the Track API.

- `web` — string. Required when `connection_mode.web` is `device` and `sdk_version.web` is `v2`.
- At most 100 characters, and must not contain line breaks. A `{{ path || fallback }}` template is measured as literal text against the same limit.

#### `anonymous_in_app` — object

Show in-app messages to website visitors you haven't identified yet. Needs in-app messaging turned on in your Customer.io workspace, and a Customer.io plan that supports anonymous in-app messages. In-app messages for identified users need no setting on `v2`.

- `web` — boolean. The dashboard defaults it to `false`.
- Applies when `sdk_version.web` is `v2`.

#### `send_page_name_in_sdk` — object

Send the `page` name to Customer.io. When `false`, Customer.io records the page URL instead.

- `web` — boolean. The dashboard defaults it to `true`; Rudder CLI doesn't fill it in.

#### `data_use_in_app` — object

Enable Customer.io in-app messages on your website.

- `web` — boolean. The dashboard defaults it to `false`.
- Applies to the `v1` web client. Rudder CLI also accepts it with `v2`, where it has no effect.

#### `auto_track_device_attributes` — object

Let Customer.io's mobile SDK track device attributes automatically. Set `false` to track them yourself.

- `android`, `ios` — booleans. The dashboard defaults both to `true`; Rudder CLI doesn't fill them in.

```yaml
auto_track_device_attributes:
  android: true
  ios: false
```

#### `background_queue_min_number_of_tasks` — object

Minimum number of tasks the Android SDK keeps in its background queue.

- `android` — a whole number written as a string, `"10"` rather than `10`. At most 100 characters, or a template.
- The dashboard defaults it to `"10"`; Rudder CLI doesn't fill it in.

#### `background_queue_seconds_delay` — object

Delay, in seconds, that the Android SDK holds events in its background queue.

- `android` — a whole number written as a string, `"30"` rather than `30`. At most 100 characters, or a template.
- The dashboard defaults it to `"30"`; Rudder CLI doesn't fill it in.

### Event filtering

> [!WARNING]
> Client-side event filtering applies only when `connection_mode.web` is `device` — the dashboard shows these controls only then, and the SDK is what applies the filter. Rudder CLI accepts the block in any mode, but it has no effect on other connections.

#### `event_filtering` — object

Restricts which `track` events the web SDK passes to Customer.io, by event name.

- Applies when `connection_mode.web` is `device`. Leave it unset otherwise.
- `whitelist` — array of event names to allow; every other `track` event is dropped.
- `blacklist` — array of event names to drop; every other `track` event is allowed.
- The two are mutually exclusive, and Rudder CLI enforces it — setting both fails validation.
- Each name is at most 100 characters, or a `{{ path || fallback }}` template.

### Per-source keys

Both keys are objects keyed by the local source type — the tokens listed under [Source types](#source-types). A key naming a source type this destination doesn't support fails validation.

#### `connection_mode` — object

Maps each source type you connect to the mode its events reach Customer.io in, using the modes in [Source types](#source-types).

- An entry is required for each source type you connect — see [Connect a source](#connect-a-source).
- A mode the source type doesn't support on this destination fails validation — for example `device` for `android_kotlin`.

```yaml
connection_mode:
  web: device
  android: device
  ios: cloud
```

#### `consent_management` — object

Consent provider configuration per source type. The entry shape, accepted providers, and the rules on `resolution_strategy` and `consents` are shared across all destination types — see [Consent management](../common/README.md).

## Source types

Customer.io accepts events from these source types in the mentioned connection modes:

| Source type | Connection mode |
| :-----| :-----|
| `android` | `cloud`, `device` |
| `android_kotlin` | `cloud` |
| `ios` | `cloud`, `device` |
| `ios_swift` | `cloud` |
| `web` | `cloud`, `device` |
| `unity` | `cloud` |
| `cloud` | `cloud` |
| `react_native` | `cloud` |
| `flutter` | `cloud` |
| `cordova` | `cloud` |
| `warehouse` | `cloud` |

`web`, `android`, and `ios` offer `device` mode. The Kotlin and Swift SDKs — `android_kotlin` and `ios_swift` — are `cloud` only.

`warehouse` is the token a Reverse ETL source resolves to — see [Source types](../README.md#source-types).

## Connect a source

An event stream connection to this destination is checked against three rules at `validate` time.

**The source's type must be supported.** A source's type resolves to one of the tokens above before the check — a JavaScript source resolves to `web`, and webhook and server-side SDK sources resolve to `cloud`. Every type an event stream or Reverse ETL source can resolve to is supported here, so this check always passes.

**The destination config must carry a `connection_mode` entry for that source type.** This lives on the destination spec, not on the connection spec. Without it:

```text
destination 'customerio-prod' config has no 'connection_mode' entry for source type 'web'
```

**Every source needs `api_key` and `site_id`, except `web` connecting in `device` mode.** Without them:

```text
destination 'customerio-prod' config is missing fields required to connect a 'cloud' source: api_key, site_id
```

What `web` needs in `device` mode depends on the other source types and on `sdk_version` — see [Key dependencies](#key-dependencies).

## Reverse ETL connections

A Reverse ETL connection to Customer.io runs Customer.io's own flow. The connection names the Customer.io object it syncs under `destination_config`:

```yaml
version: rudder/v1
kind: retl-connections
metadata:
  name: retl-connections
spec:
  connections:
    - id: users-to-customerio
      source: "#retl-source-sql-model:users"
      destination: "#destination:customerio-prod"
      config:
        sync_behaviour: upsert
        schedule:
          type: basic
          every_minutes: 60
        identifiers:
          - from: user_id
            to: id
        mappings:
          - from: first_name
            to: first_name
        destination_config:
          object: person
```

- `destination_config.object` is required, and `destination_config.audience_id` is not allowed. Rudder CLI accepts any object name, because the backend checks it against your Customer.io workspace.
- `identifiers` target Customer.io identifiers, such as `id` or `email`. No target is reserved.
- `mappings` are the custom attributes the sync writes, one per column.
- `sync_behaviour` is `upsert` or `mirror`.
- `object`, `event`, `constants` and `cursor_column` are not allowed.
- Several Reverse ETL sources can connect to the same Customer.io destination. A source and a destination still connect once per project.
- `destination_config` can't change after the connection is created. Delete and recreate the connection to sync another object.

### Legacy JSON mapper connections

Connections made before Customer.io had its own flow use the JSON mapper: they carry `event`, `constants` and identifiers aimed at `user_id` or `anonymous_id`, and no `destination_config`. The backend still stores and syncs them. `rudder-cli import` writes one as a JSON mapper spec without `destination_config`, and `validate` checks it as a JSON mapper connection.

Rudder CLI can update an imported legacy connection, but it can't create one:

- `enabled`, `schedule`, `identifiers`, `mappings` and `sync_settings` can change.
- `constants`, `event`, `cursor_column` and `sync_behaviour` are immutable. The backend refuses `constants` in any update to a Customer.io connection, so Rudder CLI never sends them, and refuses a change to them at `apply`.
- `sync_behaviour` is `upsert`, because the JSON mapper doesn't support `mirror`.
- The backend creates only destination-specific connections on Customer.io. `apply` refuses a new connection without `destination_config`, or a legacy connection moved to another source or destination, before calling the API:

```text
destination api type "CUSTOMERIO": customerio destinations create destination-specific connections only; add destination_config.object
```

A spec without `destination_config` that fails the JSON mapper checks also gets a `validate` error naming the missing `destination_config`, since a new connection that forgot the block is the likelier case.

## Linked account

A `DESTINATION_CUSTOMERIO_API_KEY` account holds the site ID, API key and data center in one place, so several destinations can share them. RudderStack merges the account's `siteID`, `apiKey` and `datacenter` over the destination config when it delivers events. Rudder CLI creates, updates, imports and deletes the account from an `account` spec:

```yaml
version: rudder/v1
kind: account
metadata:
  name: customerio-account
spec:
  id: customerio-account
  name: Customer.io (prod)
  account_definition_name: DESTINATION_CUSTOMERIO_API_KEY
  config:
    siteID: "cio-site-id"
    datacenter: US
    apiKey: "{{ .CUSTOMERIO_API_KEY }}"
```

`apiKey` is the account's secret, and `siteID` and `datacenter` are its options. The keys are spelled as the destination's API config keys, not as the destination spec's `site_id` and `datacenter`.

The destination names the account. It drops `api_key`, and may keep `site_id` and `datacenter`:

```yaml
config:
  rudder_account_id: "#account:customerio-account"
  datacenter: US
  user_id_identifier_type: id
  connection_mode:
    warehouse: cloud
```

- Each connection checks the keys its own mode needs (see the table below). A key the destination doesn't set must come from the account. When the account spec is in the project, validation also checks that it has a value for that key. An account named by its ID can't be checked locally, so validation skips it.
- One account can serve device-mode, cloud-mode and Reverse ETL connections, or any mix of them. Only the connections that use it decide which keys it needs.
- Setting `api_key` beside `rudder_account_id` fails validation. The account holds the API key as a secret and overrides the destination's copy at delivery, so a copy would never be used.
- `site_id` and `datacenter` are the account's options. Beside `rudder_account_id` they are plain values, not secrets: write `site_id` as a literal, not a `{{ .VAR }}` reference. The account's values still win at delivery.
- The account must be a `DESTINATION_CUSTOMERIO_API_KEY` account. Validation refuses a reference to an account of another definition.
- `rudder-cli import workspace` writes `rudder_account_id` as a reference to the account spec it writes beside the destination, and writes `site_id` and `datacenter` as the destination returns them. It never writes `api_key`.
- A destination that still carries an `api_key`, or an option the spec leaves out, shows one change on the next plan. `apply` replaces the whole destination config, which removes those keys, and the plan is clean after that.

| Connection | Mode | Keys it needs |
| --- | --- | --- |
| `android`, `ios` | device | `api_key`, `site_id` |
| `web` | device | none |
| Every event stream source type | cloud | `api_key`, `site_id` |
| Reverse ETL (`warehouse`) | cloud | `api_key`, `site_id` |

## Secrets

`api_key` and `site_id` are the secret keys. While `rudder_account_id` is set, `site_id` isn't one: see [Linked account](#linked-account). Write each as a `{{ .VAR }}` reference — [Secrets](../README.md#secrets) covers supplying the values and what `import` writes:

```yaml
config:
  site_id: "{{ .CUSTOMERIO_SITE_ID }}"
  api_key: "{{ .CUSTOMERIO_API_KEY }}"
```

In web device mode the site ID (`v1`) or `write_key` (`v2`) is embedded in the page's JavaScript, so masking it protects your YAML, not the value itself. `write_key` isn't treated as a secret.
