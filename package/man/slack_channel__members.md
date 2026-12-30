#### Description

List a channel's members via `conversations.members`. By default each ID is enriched with the member's `name` and `real_name`; pass `--ids true` to print the raw ID list only.

#### Usage

```console
aux4 slack channel members <channel> [--ids <true|false>] [--as user|bot]
```

channel       Channel ID (C…) or #name (required)
--ids         Print raw member IDs only (default: false)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel members "#general"
```

```json
{
  "ok": true,
  "channel": "C123GENERAL",
  "members": [ { "id": "U0USER", "name": "sally", "real_name": "Sally Ride" } ]
}
```
