#### Description

Add an emoji reaction to a message via `reactions.add`. Give the emoji name without colons, the message timestamp, and a target (`--channel` or `--users`).

#### Usage

```console
aux4 slack channel message react add --channel <channel> --ts <ts> --emoji <name> [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--ts          Message timestamp (required)
--emoji       Emoji name without colons, e.g. thumbsup (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message react add --channel "#ops" --ts 1700000001.000100 --emoji thumbsup
```

```json
{
  "ok": true
}
```
