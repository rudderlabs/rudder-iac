# Facebook Custom Audience (`fb_custom_audience`)

Facebook Custom Audience is an audience destination. RudderStack syncs the rows of a Reverse ETL source into a Meta custom audience, adding and removing members as the rows change.

In a Facebook Custom Audience destination spec:

- `type: fb_custom_audience`
- `definition_version: 1`

> [!NOTE]
> `fb_custom_audience` is an [unverified destination type](../README.md#unverified-destination-types). Rudder CLI registers it only when the `unverifiedDestinations` experimental flag is on.

## Sample configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: fb-custom-audience-prod
spec:
  id: fb-custom-audience-prod
  display_name: Facebook Custom Audience Production
  type: fb_custom_audience
  definition_version: 1
  enabled: true
  config:
    rudder_account_id: fb-audience-account
    ad_account_id: act_1234567890
    user_schema:
      - EMAIL
      - PHONE
      - FN
      - LN
    is_hash_required: true
    type: FILE_IMPORTED
    sub_type: MULTI_HASHES

    connection_mode:
      warehouse: cloud
```

## Config keys

`config` accepts only the keys listed below. The [shared config key rules](../README.md#config-key-rules) cover unknown keys and defaults.

### Connection

#### `rudder_account_id` — string, required

The RudderStack account holding the Meta access token. Create the account in the dashboard and name it here; Rudder CLI does not manage accounts, and a value naming no account in the workspace fails at apply with `Account not found with given id in the workspace`.

- At most 100 characters, and must not contain line breaks.
- Rudder CLI resolves a `{{ .VAR }}` reference from a variable file before it validates, so the limit applies to the resolved value. Upstream declares the bare constraint with no template alternative, so a destination-side template that survives substitution is judged as an ordinary literal.

#### `ad_account_id` — string

Meta ad account the audience belongs to, such as `act_1234567890`. **Required to connect a Reverse ETL source** — see [Connect a source](#connect-a-source).

#### `audience_id` — string

Existing Meta custom audience to sync into. Required to connect a cloud-mode event stream source; a Reverse ETL connection does not use it.

#### `access_token`, `app_secret` — string, secret

Meta credentials from before account linking. `rudder_account_id` supplies them now, so leave both out unless an existing destination carries them. Both are [secret keys](#secrets).

### Audience shape

#### `user_schema` — list of strings

Identifiers Meta matches members on. Accepted members: `EMAIL`, `PHONE`, `GEN`, `MADID`, `EXTERN_ID`, `DOBY`, `DOBM`, `DOBD`, `LN`, `FN`, `FI`, `CT`, `ST`, `ZIP`, `COUNTRY`.

Meta ORs across identifiers, so more mappings raise the match rate. `FN`, `LN`, `CT`, `ST`, `ZIP` and `COUNTRY` only contribute when sent together.

- Defaults to `[EMAIL]`. Rudder CLI applies that default when the spec omits the key, matching what the backend stores, so an omitted key does not diff on later applies. Set it explicitly to match on more than email.

#### `is_hash_required` — boolean, default `true`

Whether RudderStack SHA256-hashes the identifier values before sending them. Leave it on and send raw warehouse values; pre-hashed input double-hashes and matches nothing.

#### `is_raw` — boolean, default `false`

#### `disable_format` — boolean, default `false`

Turns off the normalization RudderStack applies before hashing (email lowercasing, phone digit stripping, ZIP trimming).

#### `type` — string, default `NA`

Meta audience type. One of `UNKNOWN`, `FILE_IMPORTED`, `EVENT_BASED`, `SEED_BASED`, `THIRD_PARTY_IMPORTED`, `COPY_PASTE`, `CONTACT_IMPORTER`, `HOUSEHOLD_AUDIENCE`, `NA`. A warehouse sync is `FILE_IMPORTED`.

#### `sub_type` — string, default `NA`

Meta audience subtype, one of the 50 values Meta's API accepts. A warehouse sync of hashed identifiers is `MULTI_HASHES`.

### Per-source keys

Both keys are objects keyed by the local source type — the tokens listed under [Source types](#source-types).

#### `connection_mode` — object

Maps each source type you connect to the mode its events reach the destination in. Facebook Custom Audience accepts `cloud` for every source type it supports.

A Reverse ETL connection needs no `warehouse` entry: `cloud` is the only mode a warehouse source runs in, so an absent entry means `cloud`, and `ad_account_id` is still required.

#### `consent_management` — object

Consent provider configuration per source type. The entry shape, accepted providers, and the rules on `resolution_strategy` and `consents` are shared across all destination types — see [Consent management](../common/README.md).

## Source types

| Source type | Connection mode |
| :-----| :-----|
| `cloud` | `cloud` |
| `warehouse` | `cloud` |

`warehouse` is the token a Reverse ETL source resolves to — see [Source types](../README.md#source-types). Upstream also lists `shopify`, which Rudder CLI never declares because it cannot produce that token.

## Connect a source

A Reverse ETL source cannot be connected to this destination from a spec yet. The API needs a per-connection `audienceId` that `retl-connections` has no field for ([DEX-875](https://linear.app/rudderstack/issue/DEX-875)), so `rudder-cli validate` refuses the connection with `cannot be connected from a spec yet`. Create the connection in the dashboard.

The destination itself, its credentials and its audience shape are managed from a spec as described above.

## Secrets

`access_token` and `app_secret` are the secret keys. Write each as a `{{ .VAR }}` reference — [Secrets](../README.md#secrets) covers supplying the values and what `import` writes.
