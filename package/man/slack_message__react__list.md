#### Description

List the reactions on a message via `reactions.get`. Target with `--channel` or `--users` and give the message timestamp.

#### Usage

```console
aux4 slack channel message react list --channel <channel> --ts <ts> [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Message timestamp (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message react list --channel "#ops" --ts 1700000001.000100
```

```json
{
  "ok": true,
  "message": { "reactions": [ { "name": "thumbsup", "count": 2 } ] }
}
```
