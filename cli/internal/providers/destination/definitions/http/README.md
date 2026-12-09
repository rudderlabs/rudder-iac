# HTTP Webhook (`http`)

HTTP Webhook sends each event to an HTTP endpoint you own. You choose the method, body format, authentication, and — when the default passthrough doesn't suit the endpoint — how RudderStack maps the event onto the outgoing request.

In an HTTP Webhook destination spec:

- `type: http`
- `definition_version: 1`, which is what this page documents, or `2` behind an experimental flag — see [Definition version 2](#definition-version-2)

## Sample configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: orders-webhook-prod
spec:
  id: orders-webhook-prod
  display_name: Orders Webhook Production
  type: http
  definition_version: 1
  enabled: true
  config:
    api_url: https://api.example.com/v1/events
    method: POST
    format: JSON

    auth: apiKeyAuth
    api_key_name: "{{ .WEBHOOK_API_KEY_NAME }}"
    api_key_value: "{{ .WEBHOOK_API_KEY }}"

    is_default_mapping: false
    properties_mapping:
      - to: $.eventName
        from: $.event
      - to: $.customer.id
        from: $.userId
    query_params:
      - to: source
        from: rudderstack
    headers:
      - to: X-Request-Source
        from: "{{ .WEBHOOK_HEADER_VALUE }}"
    path_params:
      - path: $.properties.accountId

    is_batching_enabled: true
    max_batch_size: "50"

    connection_mode:
      web: cloud
      cloud: cloud
    consent_management:
      web:
        - provider: oneTrust
          consents:
            - analytics
```

The above example uses API key authentication and custom request mapping. `xml_root_key` is omitted because it applies only when `format` is `XML`. Several keys apply only in certain combinations — see [Key dependencies](#key-dependencies).

## Config keys

`config` accepts only the keys listed below. The [shared config key rules](../README.md#config-key-rules) cover unknown keys, defaults, and immutability.

### Key dependencies

Several keys depend on another key's value. Rudder CLI enforces the **Required** rows below: the credentials for the chosen `auth`, and `max_batch_size` whenever batching is on, for any `format`. It accepts the **Applies** rows whatever the other key says, so a key that doesn't apply is stored and ignored rather than rejected.

| Key | Depends on |
| :-----| :-----|
| `username`, `password` | **Required** when `auth` is `basicAuth` |
| `bearer_token` | **Required** when `auth` is `bearerTokenAuth` |
| `api_key_name`, `api_key_value` | **Required** when `auth` is `apiKeyAuth` |
| `max_batch_size` | **Required** when `is_batching_enabled` is `true` |
| `is_batching_enabled` | **Applies** when `format` is `JSON` |
| `xml_root_key` | **Applies** when `format` is `XML` |
| `properties_mapping` | **Applies** when `is_default_mapping` is `false` |

### Endpoint

#### `api_url` — string, required

Endpoint RudderStack sends events to. Both `http` and `https` are accepted; an `https` endpoint needs a valid TLS certificate for delivery to succeed.

- Must be a public domain URL: a scheme, at least one dot-separated label followed by an alphabetic top-level domain, an optional port, and an optional path.
- A bare hostname, a bare IP address, `localhost` in any form, and `ngrok.io` addresses are all rejected.

To append path or query segments built from the event, use `path_params` and `query_params` rather than writing them into this value.

#### `method` — string, required

HTTP method of the outgoing request: `POST`, `PUT`, `PATCH`, `GET`, or `DELETE`.

- The dashboard defaults this to `POST`. Rudder CLI requires it explicitly.
- A spec that omits this key fails validation.

#### `format` — string, required

Body format of the outgoing request: `JSON`, `XML`, or `FORM`.

- The dashboard defaults this to `JSON`. Rudder CLI requires it explicitly.
- A spec that omits this key fails validation.
- The value also decides whether `xml_root_key` and `is_batching_enabled` apply.

#### `xml_root_key` — string

Root key wrapping every mapped field in the request body.

- Applies when `format` is `XML`.
- At most 100 characters, and must not contain line breaks.

### Authentication

#### `auth` — string, required

Authentication method for the request: `noAuth`, `basicAuth`, `bearerTokenAuth`, or `apiKeyAuth`.

- The dashboard defaults this to `noAuth`. Rudder CLI requires it explicitly.
- A spec that omits this key fails validation.
- The value decides which credential keys below are required.

#### `username` — string, required, secret

Username for basic authentication.

- Required when `auth` is `basicAuth`.
- 1 to 100 characters, and must not contain line breaks.

#### `password` — string, required, secret

Password for basic authentication.

- Required when `auth` is `basicAuth`.
- At most 100 characters, and must not contain line breaks.

#### `bearer_token` — string, required, secret

Token sent in the `Authorization` header.

- Required when `auth` is `bearerTokenAuth`.
- 1 to 2048 characters, and must not contain line breaks.

#### `api_key_name` — string, required, secret

Name of the header carrying the API key — for example `X-Api-Key`, which is what the dashboard prefills.

- Required when `auth` is `apiKeyAuth`.
- 1 to 100 characters, with no whitespace.

Rudder CLI treats the header **name** as a secret as well as its value, so write it as a `{{ .VAR }}` reference — see [Secrets](#secrets).

#### `api_key_value` — string, required, secret

Value of the API key header.

- Required when `auth` is `apiKeyAuth`.
- 1 to 100 characters, and must not contain line breaks.

### Request mapping

By default the source event is sent through unmodified. The keys in this group either turn that off and reshape the body, or add to the request URL and headers — those additions apply either way.

Each mapping entry pairs a `from` (where the value comes from) with a `to` (where it lands on the outgoing request). A `from` is a JSONPath into the source event, such as `$.properties.orderId`, or a bare constant such as `rudderstack`. A quoted constant like `"EUR"` is not valid.

> [!WARNING]
> If you define more than one mapping for the same key, only the first is used and the rest are ignored.

#### `is_default_mapping` — boolean, default `true`

Send the source event payload as it is, without applying `properties_mapping`. This is what the dashboard calls **Send the event payload as is**.

Set it to `false` to shape the body yourself. When `format` is `XML` and this stays `true`, the unmodified payload is sent under `xml_root_key`.

#### `properties_mapping` — array of objects

Maps fields of the source event onto the request body.

- Applies when `is_default_mapping` is `false`.
- `to` — JSONPath of the field on the outgoing request. Must be a JSONPath or empty; a bare token like `properties.value` is rejected.
- `from` — JSONPath into the source event, or a constant of up to 100 characters from letters, digits, and ``! # $ % & ' * + . ^ _ ` | ~ -``. Spaces and characters such as `/ : @ ;` are rejected.

```yaml
properties_mapping:
  - to: $.messageType
    from: $.type
  - to: $.customer.firstName
    from: $.traits.firstName
```

#### `query_params` — array of objects

Query parameters appended to `api_url`.

- `to` — parameter name. Must be a plain token of up to 100 characters, not a JSONPath.
- `from` — JSONPath into the source event, or a constant of up to 100 characters from letters, digits, spaces, and ``! # $ % & ' * + . ^ _ ` | ~ -``. Characters such as `/ : @ ;` are rejected.

```yaml
query_params:
  - to: source
    from: rudderstack
  - to: order_id
    from: $.properties.orderId
```

#### `headers` — array of objects

Headers added to the outgoing request.

- `to` — header name. Must be a plain token of up to 100 characters, not a JSONPath.
- `from` — JSONPath into the source event, or a constant of up to 100 characters from letters, digits, spaces, `/`, `\`, and ``! # $ % & ' * + . ^ _ ` | ~ -``. Characters such as `: ; = ,` are rejected. **Secret** — see [Secrets](#secrets).

```yaml
headers:
  - to: X-Request-Source
    from: rudderstack
```

#### `path_params` — array of objects

Path segments appended to `api_url`, in the order listed.

- `path` — JSONPath into the source event, or a plain token of up to 100 characters. A quoted value like `"order"` is rejected.

```yaml
path_params:
  - path: accounts
  - path: $.properties.accountId
```

### Batching

#### `is_batching_enabled` — boolean, default `false`

Collect events and send them as a JSON array — `[{event1},{event2},...]` — instead of one request per event.

- Applies when `format` is `JSON`.
- A batch is sent when it reaches `max_batch_size`, or after five seconds, whichever comes first.

#### `max_batch_size` — string, required

Largest number of events in one batch, written as a string rather than a number.

- Required when `is_batching_enabled` is `true`.
- Applies when `format` is `JSON`.
- A string integer from `1` to `100`.

```yaml
is_batching_enabled: true
max_batch_size: "50"
```

### Event filtering

#### `event_filtering` — object

Restricts which `track` events reach the destination, by event name.

- `whitelist` — array of event names to allow; every other `track` event is dropped.
- `blacklist` — array of event names to drop; every other `track` event is allowed.
- The two are mutually exclusive, and Rudder CLI enforces it — setting both fails validation. Omit the block entirely to filter nothing.
- Each name is at most 100 characters, or a `{{ path || fallback }}` template.

```yaml
event_filtering:
  whitelist:
    - Order Completed
    - Order Refunded
```

> [!WARNING]
> Client-side event filtering is applied by the device SDK, so it covers destinations reached in device mode. HTTP Webhook connects in `cloud` mode only, for every source type, which is why the dashboard doesn't offer these controls for it. Rudder CLI accepts and sends the keys regardless.
>
> Filter events with a transformation instead.

### Per-source keys

Both keys are objects keyed by the local source type — the tokens listed under [Source types](#source-types). A key naming a source type this destination doesn't support fails validation.

#### `connection_mode` — object

Maps each source type you connect to the mode its events reach the endpoint in, using the modes in [Source types](#source-types).

- An entry is required for each source type you connect — see [Connect a source](#connect-a-source).

```yaml
connection_mode:
  web: cloud
  cloud: cloud
```

#### `consent_management` — object

Consent provider configuration per source type. The entry shape, accepted providers, and the rules on `resolution_strategy` and `consents` are shared across all destination types — see [Consent management](../common/README.md).

## Source types

HTTP Webhook accepts events from these source types in the mentioned connection modes:

| Source type | Connection mode |
| :-----| :-----|
| `android` | `cloud` |
| `android_kotlin` | `cloud` |
| `ios` | `cloud` |
| `ios_swift` | `cloud` |
| `web` | `cloud` |
| `unity` | `cloud` |
| `react_native` | `cloud` |
| `flutter` | `cloud` |
| `cordova` | `cloud` |
| `cloud` | `cloud` |
| `warehouse` | `cloud` |

Every source type is `cloud` only — events reach the endpoint from RudderStack's servers, never in device mode.

`warehouse` is the token a Reverse ETL source resolves to — see [Source types](../README.md#source-types).

## Connect a source

An event stream connection to this destination is checked against two rules at `validate` time.

**The source's type must be supported.** A source's type resolves to one of the tokens above before the check — a JavaScript source resolves to `web`, and webhook and server-side SDK sources resolve to `cloud`. Every type an event stream or Reverse ETL source can resolve to is supported here, so this check always passes.

**The destination config must carry a `connection_mode` entry for that source type.** This lives on the destination spec, not on the connection spec. Without it:

```text
destination 'orders-webhook-prod' config has no 'connection_mode' entry for source type 'web'
```

HTTP Webhook needs no additional config keys to connect a source of any type.

A Reverse ETL connection reaches this destination as source type `warehouse`. It needs no `connection_mode` entry, since `cloud` is the only mode a warehouse source runs in; `connection_mode.warehouse: cloud` is accepted but optional.

## Secrets

Rudder CLI treats six keys as secrets: `username`, `password`, `bearer_token`, `api_key_name`, `api_key_value`, and every `headers` entry's `from` value. Write each as a `{{ .VAR }}` reference — [Secrets](../README.md#secrets) covers supplying the values and what `import` writes:

```yaml
config:
  auth: apiKeyAuth
  api_key_name: "{{ .WEBHOOK_API_KEY_NAME }}"
  api_key_value: "{{ .WEBHOOK_API_KEY }}"
  headers:
    - to: X-Request-Source
      from: "{{ .WEBHOOK_HEADER_VALUE }}"
```

Note that:

- `api_key_name` is secret even though it's the header name, not the key itself.
- Every header value is secret, including constants such as `application/json`.

## Definition version 2

Version 2 is the config surface of HTTP Webhook 2.0 upstream. It is registered behind the `unverifiedDestinations` experimental flag that the [shared README](../README.md#unverified-destination-types) describes, and version 1 stays the default: a spec gets version 2 only by writing `definition_version: 2`.

What changes from version 1:

| | Version 1 | Version 2 |
| :-----| :-----| :-----|
| Credentials | inline: `auth`, `username`, `password`, `bearer_token`, `api_key_name`, `api_key_value` | a linked account named by `rudder_account_id`; every inline key is rejected |
| Request body | `is_default_mapping` with `properties_mapping` | `request_body_template`, required |
| Batching | `is_batching_enabled` plus `max_batch_size` up to 100 | `max_batch_size` up to 5000, required unless `format` is `FORM` |
| Message types | every type is sent | `supported_message_types`, required, a set of `identify`, `track`, `page`, `screen`, `group`, `alias` |
| Per-event mapping | none | `event_overrides`, up to 20 |
| Reverse ETL | `warehouse` is a supported source type | dropped, so an rETL connection still needs `definition_version: 1` |
| `xml_root_key` | accepted | not modelled |

Each `event_overrides` entry names the events it applies to and replaces at least one part of the request for them:

- `name` — required, 1 to 100 characters, must hold a non-space character.
- `events` — required, 1 to 100 event names, each non-blank, no duplicates.
- `request_body_template`, `max_batch_size`, `query_params`, `path_params` — at least one must be written. Writing a key as `""` is rejected, since the API rejects an empty value for either; leave the key out instead.
- `max_batch_size` may not appear on any override when `format` is `FORM`, which sends one event per request.

### Sample version 2 configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: orders-webhook-prod
spec:
  id: orders-webhook-prod
  display_name: Orders Webhook Production
  type: http
  definition_version: 2
  enabled: true
  config:
    api_url: https://api.example.com/v1/events
    method: POST
    format: JSON
    authentication_enabled: true
    rudder_account_id: acc-123
    supported_message_types:
      - identify
      - track
      - page
      - screen
      - group
      - alias
    request_body_template: '{"event": "{{ message.event }}"}'
    max_batch_size: "50"
    query_params:
      - to: event name
        from: $.event
    headers:
      - to: X-Api-Key
        from: $.context.token
    path_params:
      - path: $.userId
    event_overrides:
      - name: checkout
        events:
          - Order Completed
          - Checkout Started
        request_body_template: '{"id": "{{ message.userId }}"}'
        max_batch_size: "10"
        query_params:
          - to: source
            from: cli
        path_params:
          - path: $.orderId
    connection_mode:
      cloud: cloud
```

`rudder-cli docs destination http --definition-version 2` prints the key-by-key reference, read from the definition compiled into your binary.
