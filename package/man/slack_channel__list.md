#### Description

List channels via `conversations.list`. Filter by `--types` and cap with `--limit`. Pass `--find <query>` to keep only channels whose name contains the query (case-insensitive).

#### Usage

```console
aux4 slack channel list [--types <types>] [--limit <n>] [--find <query>] [--as user|bot]
```

--types       Comma-separated conversation types (default: public_channel)
--limit       Number of channels to return (default: 100)
--find        Filter channels by a substring of the name
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel list --find ops
```

```json
{
  "ok": true,
  "query": "ops",
  "channels": [ { "id": "C123OPS", "name": "ops" } ]
}
```
