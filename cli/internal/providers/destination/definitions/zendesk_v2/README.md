# Zendesk OAuth (`zendesk`, version 2)

Zendesk v2 authenticates through a Zendesk OAuth account connected in the RudderStack dashboard. Use `type: zendesk` and `definition_version: 2`; [Zendesk v1](../zendesk/README.md) remains the verified API-token definition. Version 2 is unverified: set `RUDDERSTACK_CLI_EXPERIMENTAL=true` and `RUDDERSTACK_X_UNVERIFIED_DESTINATIONS=true` to register it. Your workspace must also be entitled to use Zendesk v2 (`AMP_enable-zendesk-v2-destination`).

## Sample configuration

```yaml
version: rudder/v1
kind: destination
metadata:
  name: zendesk-prod
spec:
  id: zendesk-prod
  display_name: Zendesk Production
  type: zendesk
  definition_version: 2
  enabled: true
  config:
    rudder_account_id: oauth-zendesk-account
    source_name: Acme Web
    search_by_external_id: true
    connection_mode:
      web: cloud
      cloud: cloud
    consent_management:
      web:
        - provider: oneTrust
          consents:
            - analytics
```

Replace `oauth-zendesk-account` with the **literal remote ID** of an existing Zendesk OAuth account created in the dashboard (`rudder-cli workspace accounts list` shows IDs). Rudder CLI cannot create or adopt a `DESTINATION_ZENDESK_OAUTH` account: `#account:<id>` references are not available for `zendesk`. The CLI checks that the ID is nonempty, single-line, and at most 100 characters, but only the backend can check that it refers to a valid account. Templates do not bypass the length limit. No `email`, `api_token`, or `domain` keys (or destination secret variables) are accepted in v2.

## Config keys

| Key | Type | Behavior |
| :--- | :--- | :--- |
| `rudder_account_id` | string | Required; literal OAuth account ID, 1–100 characters on one line |
| `source_name` | string | Optional; single-line, at most 100 characters, or a `{{ path || fallback }}` template |
| `create_users_as_verified` | boolean | Defaults to `false` |
| `send_group_calls_without_user_id` | boolean | Defaults to `false` |
| `remove_users_from_organization` | boolean | Defaults to `false` |
| `search_by_external_id` | boolean | Defaults to `false`; controls updating a user's primary email |
| `connection_mode` | object | Maps connected event-stream source types to `cloud`; `warehouse` is optional for Reverse ETL |
| `consent_management` | object | Per-source consent configuration; see [shared consent rules](../common/README.md) |

The other v1 user and organization behaviors still apply; consult [v1's settings](../zendesk/README.md#users-and-organizations). v2 accepts `android`, `android_kotlin`, `ios`, `ios_swift`, `web`, `unity`, `react_native`, `flutter`, `cordova`, `cloud`, and `warehouse`, all cloud-only. For an event-stream connection, set `connection_mode.<source_type>: cloud`. An omitted `connection_mode.warehouse` is implied as cloud for Reverse ETL. Unknown config keys fail validation; updates replace the destination's config, so include optional keys you want to preserve.
