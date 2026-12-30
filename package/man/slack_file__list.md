#### Description

List files via `files.list`. Filter by `--channel` (an ID or `#name`) and cap with `--limit`.

#### Usage

```console
aux4 slack file list [--channel <channel>] [--limit <n>] [--as user|bot]
```

--channel     Channel ID (C…) or #name to filter by
--limit       Number of files to return (default: 20)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack file list --channel "#ops"
```

```json
{
  "ok": true,
  "files": [ { "id": "F123UPLOAD", "name": "notes.txt" } ]
}
```
