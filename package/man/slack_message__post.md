#### Description

Post a message to a channel or DM via `chat.postMessage`. Target the conversation with `--channel` (an ID, `#name`, or conversation ID) or `--users` (comma-separated user IDs, opened as a DM); at least one is required.

The text is enriched before sending: bare `@handle` becomes `<@USERID>` (matched by unique name, unique display/real name, or `users.lookupByEmail` for email-shaped tokens), bare `#channel-name` becomes `<#CHANNELID>`, and already-formatted tokens are left untouched. `--broadcast here|channel|everyone` appends `<!here>`/`<!channel>`/`<!everyone>`. Use `--thread <ts>` to post into a thread or `--blocks <json>` for Block Kit.

#### Usage

```console
aux4 slack channel message post --channel <channel> --text <text> [--thread <ts>] [--broadcast here|channel|everyone] [--blocks <json>] [--as user|bot]
```

--channel     Target conversation: channel ID (C…), #name, or conversation ID
--users       Target a DM/mpim by comma-separated user IDs (instead of --channel)
--text        The message text (bare @handle and #channel tokens are resolved to links)
--thread      Parent message timestamp to post into a thread
--broadcast   Append a channel-wide mention: here, channel, or everyone
--blocks      Block Kit JSON array for advanced layouts
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack channel message post --channel "#ops" --text "Deploy done, thanks @sally" --broadcast here
```

```json
{
  "ok": true,
  "channel": "C123OPS",
  "ts": "1700000001.000100"
}
```
