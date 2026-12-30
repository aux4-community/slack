#### Description

Delete a message via `chat.delete` (prompts for confirmation; bypass with `--yes`). Target with `--channel` or `--users`. A message can only be deleted by the identity that authored it.

#### Usage

```console
aux4 slack channel message delete --channel <channel> --ts <ts> [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Timestamp of the message to delete (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message delete --channel "#ops" --ts 1700000001.000100 --yes
```

```json
{
  "ok": true,
  "channel": "C123OPS",
  "ts": "1700000001.000100"
}
```
