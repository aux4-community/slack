#### Description

List your open direct message and multi-person DM conversations via `conversations.list` filtered to `im,mpim`.

#### Usage

```console
aux4 slack dm list [--limit <n>] [--as user|bot]
```

--limit       Number of conversations to return (default: 100)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack dm list
```

```json
{
  "ok": true,
  "channels": [ { "id": "D123DM" } ]
}
```
