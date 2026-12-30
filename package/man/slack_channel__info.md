#### Description

Show metadata about a single channel via `conversations.info`. The channel may be an ID or a `#name`.

#### Usage

```console
aux4 slack channel info <channel> [--as user|bot]
```

channel       Channel ID (C…) or #name (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel info "#general"
```

```json
{
  "ok": true,
  "channel": { "id": "C123GENERAL", "name": "general" }
}
```
