#### Description

Reply to a message in its thread via `chat.postMessage` with `thread_ts`. Target with `--channel` or `--users`. The reply text is enriched like `post`, and `--broadcast` appends a channel-wide mention.

#### Usage

```console
aux4 slack channel message reply --channel <channel> --ts <ts> --text <text> [--broadcast here|channel|everyone] [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Timestamp of the parent message (required)
--text        The reply text
--broadcast   Append a channel-wide mention
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message reply --channel "#ops" --ts 1700000001.000100 --text "On it!"
```

```json
{
  "ok": true,
  "channel": "C123OPS",
  "ts": "1700000002.000100"
}
```
