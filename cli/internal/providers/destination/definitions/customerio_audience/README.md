# Customer.io Audience (`customerio_audience`)

Customer.io Audience is a Reverse ETL destination. RudderStack syncs rows from a warehouse into a Customer.io manual segment, adding people to the segment and removing them as the rows change.

In a Customer.io Audience destination spec:

- `type: customerio_audience`
- `definition_version: 1`

> [!NOTE]
> `customerio_audience` is an [unverified destination type](../README.md#unverified-destination-types). Rudder CLI registers it only when the `unverifiedDestinations` experimental flag is on.

## Sample configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: customerio-audience-prod
spec:
  id: customerio-audience-prod
  display_name: Customer.io Audience Production
  type: customerio_audience
  definition_version: 1
  enabled: true
  config:
    site_id: "{{ .CUSTOMERIO_SITE_ID }}"
    api_key: "{{ .CUSTOMERIO_TRACK_API_KEY }}"
    app_api_key: "{{ .CUSTOMERIO_APP_API_KEY }}"
    region: US

    connection_mode:
      warehouse: cloud
```

The above example uses `{{ .VAR }}` references for the site ID and both API keys — see [Secrets](#secrets). Rudder CLI connects Reverse ETL sources to it, but no event stream source — see [Connect a source](#connect-a-source).

## Config keys

`config` accepts only the keys listed below. The [shared config key rules](../README.md#config-key-rules) cover unknown keys, defaults, and immutability.

> [!NOTE]
> Customer.io Audience accepts only `record` events — the rows a Reverse ETL sync produces — and runs only in `cloud` mode.

### Connection

#### `rudder_account_id` — string

The Customer.io Audience account that holds this destination's credentials, instead of `site_id`, `api_key`, `app_api_key` and `region`. See [Linked account](#linked-account).

- Write `"#account:<id>"` to name an account spec in the project, or the account's ID.
- When it's set, `site_id`, `api_key`, `app_api_key` and `region` aren't required. The keys the account holds as secrets, `api_key` and `app_api_key`, aren't allowed beside it: validation reports, for example, `'api_key' cannot be set beside 'rudder_account_id'`. `site_id` and `region` are allowed.
- When it isn't set, each of the four is required: a spec that omits one fails validation with, for example, `'site_id' is required when 'rudder_account_id' is not specified`.

#### `site_id` — string, required, secret

Customer.io site ID, listed with its Track API key under **API Credentials** in your Customer.io account settings. RudderStack pairs it with `api_key` to authenticate to Customer.io's Track API.

- At most 100 characters, and must not contain line breaks.
- Templates aren't accepted in place of a literal; a template is measured as text against the same limit.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `api_key` — string, required, secret

Track API key that belongs to `site_id`.

- At most 100 characters, and must not contain line breaks, on the same terms as `site_id`.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `app_api_key` — string, required, secret

Customer.io App API key, from the **App API Keys** list under **API Credentials**. It's a different credential from the Track API key in `api_key`.

- At most 100 characters, and must not contain line breaks, on the same terms as `site_id`.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `region` — string, required

Customer.io data center your account lives in: `US` or `EU`.

- The dashboard defaults this field to `US`. Rudder CLI requires it explicitly, unless `rudder_account_id` is set.
- A spec that omits this key fails validation with `'region' is required when 'rudder_account_id' is not specified`.

### Per-source keys

Both keys are objects keyed by the local source type — the tokens listed under [Source types](#source-types). A key naming a source type this destination doesn't support fails validation.

#### `connection_mode` — object

Maps each source type you connect to the mode its events reach Customer.io Audience in. Customer.io Audience accepts only `warehouse: cloud`.

- A Reverse ETL connection doesn't need the entry: `warehouse` connects in `cloud` mode unless the destination names another mode.

```yaml
connection_mode:
  warehouse: cloud
```

#### `consent_management` — object

Consent provider configuration per source type. The entry shape, accepted providers, and the rules on `resolution_strategy` and `consents` are shared across all destination types — see [Consent management](../common/README.md).

## Source types

Customer.io Audience accepts events from these source types in the mentioned connection modes:

| Source type | Connection mode |
| :-----| :-----|
| `warehouse` | `cloud` |

`warehouse` is the token a Reverse ETL source resolves to — see [Source types](../README.md#source-types). Customer.io Audience accepts no other source type, even in the dashboard.

## Connect a source

**Event stream sources aren't supported.** Customer.io Audience accepts only `warehouse`, the type a Reverse ETL source resolves to. Every event stream source resolves to a type it doesn't accept — a JavaScript source to `web`, and webhook and server-side SDK sources to `cloud` — and reports, for example:

```text
destination 'customerio-audience-prod' (type 'customerio_audience') does not support source 'my-js-source':
source type 'web' is not among supported source types: warehouse
```

**Reverse ETL connections run Customer.io Audience's own flow.** The connection names the Customer.io segment under `destination_config`:

```yaml
version: rudder/v1
kind: retl-connections
metadata:
  name: retl-connections
spec:
  connections:
    - id: users-to-audience
      source: "#retl-source-sql-model:users"
      destination: "#destination:customerio-audience-prod"
      config:
        sync_behaviour: mirror
        schedule:
          type: manual
        identifiers:
          - from: email
            to: email
        destination_config:
          audience_id: 12345
```

- `destination_config.audience_id` is required and must be a positive integer. `destination_config.object` is not allowed.
- `identifiers` holds exactly one identifier, which targets a Customer.io identifier such as `email` or `id`.
- `sync_behaviour` is `mirror`, the only behaviour Customer.io Audience accepts.
- `object`, `event`, `constants` and `cursor_column` are not allowed.
- Several Reverse ETL sources can connect to the same Customer.io Audience destination. A source and a destination still connect once per project.
- `destination_config` can't change after the connection is created. Delete and recreate the connection to sync another segment.

Customer.io Audience has no legacy JSON mapper connections. `rudder-cli import` skips a connection without `destination_config.audienceId` and leaves it in the workspace unchanged.

## Linked account

A `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account holds the site ID, both API keys and the region in one place. RudderStack merges the account's `siteId`, `apiKey`, `appApiKey` and `region` over the destination config when it delivers. Rudder CLI creates, updates, imports and deletes the account from an `account` spec:

```yaml
version: rudder/v1
kind: account
metadata:
  name: customerio-audience-account
spec:
  id: customerio-audience-account
  name: Customer.io Audience (prod)
  account_definition_name: DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY
  config:
    siteId: "cio-site-id"
    region: US
    apiKey: "{{ .CUSTOMERIO_TRACK_API_KEY }}"
    appApiKey: "{{ .CUSTOMERIO_APP_API_KEY }}"
```

`apiKey` and `appApiKey` are the account's secrets, and `siteId` and `region` are its options. The keys are spelled as the destination's API config keys, not as the destination spec's `site_id` and `app_api_key`.

The destination names the account. It drops `api_key` and `app_api_key`, and may keep `site_id` and `region`:

```yaml
config:
  rudder_account_id: "#account:customerio-audience-account"
  region: US
  connection_mode:
    warehouse: cloud
```

- Setting `api_key` or `app_api_key` beside `rudder_account_id` fails validation. The account holds both as secrets and overrides the destination's copies at delivery, so a copy would never be used.
- `site_id` and `region` are the account's options. Beside `rudder_account_id` they are plain values, not secrets: write `site_id` as a literal, not a `{{ .VAR }}` reference. The account's values still win at delivery.
- A Reverse ETL connection needs `site_id`, `api_key`, `app_api_key` and `region`. Each one the destination doesn't set must come from the account. When the account spec is in the project, validation also checks that it has a value for each, so an account without `appApiKey` fails here. An account named by its ID can't be checked locally, so validation skips it.
- The account must be a `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account. Validation refuses a reference to an account of another definition.
- `rudder-cli import workspace` writes `rudder_account_id` as a reference to the account spec it writes beside the destination, and writes `site_id` and `region` as the destination returns them. It never writes `api_key` or `app_api_key`.
- A destination that still carries an API key, or an option the spec leaves out, shows one change on the next plan. `apply` replaces the whole destination config, which removes those keys, and the plan is clean after that.

## Secrets

`site_id`, `api_key`, and `app_api_key` are the secret keys. While `rudder_account_id` is set, `site_id` isn't one: see [Linked account](#linked-account). Write each as a `{{ .VAR }}` reference — [Secrets](../README.md#secrets) covers supplying the values and what `import` writes:

```yaml
config:
  site_id: "{{ .CUSTOMERIO_SITE_ID }}"
  api_key: "{{ .CUSTOMERIO_TRACK_API_KEY }}"
  app_api_key: "{{ .CUSTOMERIO_APP_API_KEY }}"
```
