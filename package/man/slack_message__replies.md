#### Description

Read every message in a thread via `conversations.replies`. Target with `--channel` or `--users` and give the parent message timestamp.

#### Usage

```console
aux4 slack channel message replies --channel <channel> --ts <ts> [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Timestamp of the parent message (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message replies --channel "#general" --ts 1700000001.000100
```

```json
{
  "ok": true,
  "messages": [ { "text": "parent" }, { "text": "a reply" } ]
}
```
