#### Description

Read recent messages from a channel or DM via `conversations.history`. Target with `--channel` or `--users`; `--limit` caps the result.

#### Usage

```console
aux4 slack channel message read --channel <channel> [--limit <n>] [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--limit       Number of messages to return (default: 20)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message read --channel "#general" --limit 5
```

```json
{
  "ok": true,
  "messages": [ { "user": "U0USER", "text": "hello world" } ]
}
```
