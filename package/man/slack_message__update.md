#### Description

Edit an existing message via `chat.update`. Target with `--channel` or `--users`. The new text is enriched like `post`. A message can only be edited by the identity that authored it, so choose `--as` accordingly.

#### Usage

```console
aux4 slack channel message update --channel <channel> --ts <ts> --text <text> [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Timestamp of the message to edit (required)
--text        The new message text
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message update --channel "#ops" --ts 1700000001.000100 --text "Deploy done (v2)"
```

```json
{
  "ok": true,
  "channel": "C123OPS",
  "ts": "1700000001.000100"
}
```
