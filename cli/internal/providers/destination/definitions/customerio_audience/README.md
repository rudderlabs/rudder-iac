# Customer.io Audience (`customerio_audience`)

Customer.io Audience is a Reverse ETL destination. RudderStack syncs rows from a warehouse into a Customer.io manual segment, adding people to the segment and removing them as the rows change.

In a Customer.io Audience destination spec:

- `type: customerio_audience`
- `definition_version: 1` or `2`

The two versions take different keys:

| Version | Credentials | Keys |
| :-----| :-----| :-----|
| `1` | Inline in the destination | `site_id`, `api_key`, `app_api_key`, `region`, all required |
| `2` | A linked account, which also holds the region | `rudder_account_id`, required |

`definition_version: 2` needs a `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account. See [Linked account](#linked-account).

RudderStack accepts version 2 and its account only on a workspace with the server flag `AMP_enable-customerio-audience-v2-destination`. On any other workspace, creating either returns 403, and only version 1 works. `rudder-cli docs destination customerio_audience` describes version 2, the latest, unless you pass `--definition-version 1`.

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

The above example uses `{{ .VAR }}` references for the site ID and both API keys — see [Secrets](#secrets). To keep the credentials in a Customer.io account instead, use version 2. See [Linked account](#linked-account). Rudder CLI connects Reverse ETL sources to it, but no event stream source — see [Connect a source](#connect-a-source).

## Config keys

`config` accepts only the keys listed below. The [shared config key rules](../README.md#config-key-rules) cover unknown keys, defaults, and immutability.

> [!NOTE]
> Customer.io Audience accepts only `record` events — the rows a Reverse ETL sync produces — and runs only in `cloud` mode.

### Connection

#### `rudder_account_id` — string, version 2 only, required

The `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account that holds this destination's credentials. See [Linked account](#linked-account).

- Write `"#account:<id>"` to name an account spec in the project, or write the account's ID.
- Version 1 doesn't accept it, and fails validation with `unknown config field "rudder_account_id"`.

#### `site_id` — string, version 1 only, required, secret

Customer.io site ID, listed with its Track API key under **API Credentials** in your Customer.io account settings. RudderStack pairs it with `api_key` to authenticate to Customer.io's Track API.

- At most 100 characters, and must not contain line breaks.
- Templates aren't accepted in place of a literal; a template is measured as text against the same limit.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `api_key` — string, version 1 only, required, secret

Track API key that belongs to `site_id`.

- At most 100 characters, and must not contain line breaks, on the same terms as `site_id`.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `app_api_key` — string, version 1 only, required, secret

Customer.io App API key, from the **App API Keys** list under **API Credentials**. It's a different credential from the Track API key in `api_key`.

- At most 100 characters, and must not contain line breaks, on the same terms as `site_id`.

Supply it as a `{{ .VAR }}` reference rather than a literal — see [Secrets](#secrets).

#### `region` — string, version 1 only, required

Customer.io data center your account lives in: `US` or `EU`.

- The dashboard defaults this field to `US`. Rudder CLI requires it explicitly in version 1.
- Version 2 doesn't accept it, and fails validation with `unknown config field "region"`. The account holds the region.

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

A `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account holds the site ID, both API keys and the region. RudderStack merges the account's `siteId`, `region`, `apiKey` and `appApiKey` over the destination config when it sets up a Reverse ETL connection and when it delivers. Rudder CLI creates, updates, imports and deletes the account from an `account` spec:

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
    siteId: "{{ .CUSTOMERIO_SITE_ID }}"
    region: US
    apiKey: "{{ .CUSTOMERIO_TRACK_API_KEY }}"
    appApiKey: "{{ .CUSTOMERIO_APP_API_KEY }}"
```

- `siteId` and `region` are required. The account schema defaults `region` to `US` and RudderStack stores that default, so Rudder CLI requires the key to keep the spec and the stored account equal.
- `apiKey` and `appApiKey` are the account's secrets and are both required. `siteId` and `region` are options.
- The keys are spelled as the destination's API config keys, not as the destination spec's `site_id` and `app_api_key`.

A version 2 destination names the account and has no inline credentials:

```yaml
version: rudder/v1
kind: destination
metadata:
  name: customerio-audience-prod
spec:
  id: customerio-audience-prod
  display_name: Customer.io Audience Production
  type: customerio_audience
  definition_version: 2
  enabled: true
  config:
    rudder_account_id: "#account:customerio-audience-account"
    connection_mode:
      warehouse: cloud
```

- The account must be a `DESTINATION_CUSTOMERIO_AUDIENCE_API_KEY` account. Validation refuses a reference to an account of another definition, such as a `SOURCE_POSTGRES` account.
- An account named by its ID, without `#account:`, is not checked locally. If the project manages that account, plan asks for the reference instead.
- `rudder-cli import workspace` writes a version 2 destination with `rudder_account_id` as a reference to the account spec it writes beside the destination. It writes a version 1 destination with inline keys, as before.
- To move an existing version 1 destination to an account, the recommended path is a new version 2 destination that links the account, after which you delete the old one. Changing `definition_version` from `1` to `2` on an existing destination also works: apply updates it in place, and RudderStack drops the inline keys. Changing it from `2` back to `1` fails at plan time, since RudderStack can't move a destination to a lower version.

## Secrets

In version 1, `site_id`, `api_key`, and `app_api_key` are the secret keys. Version 2 has no secret keys; the account holds them. Write each as a `{{ .VAR }}` reference — [Secrets](../README.md#secrets) covers supplying the values and what `import` writes:

```yaml
config:
  site_id: "{{ .CUSTOMERIO_SITE_ID }}"
  api_key: "{{ .CUSTOMERIO_TRACK_API_KEY }}"
  app_api_key: "{{ .CUSTOMERIO_APP_API_KEY }}"
```
