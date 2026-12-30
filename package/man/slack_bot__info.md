#### Description

Show one active bot's name, app ID, bot ID, user ID and workspace ID. This read-only command uses the active Slack login with `users:read`. It leaves your login unchanged and does not return credentials.

Supply exactly one identifier. With `--appId`, the command searches the workspace directory for an exact app ID from `bot create` or `bot list`. With `--botId`, it calls `bots.info` directly. IDs that Slack omits appear as `null`. The workspace is the current login's Slack team.

#### Usage

```console
aux4 slack bot info --appId <app-id> [--as user|bot] [--tokenFile <path>]
aux4 slack bot info --botId <bot-id> [--as user|bot] [--tokenFile <path>]
```

Use `--as` to require a matching login and `--tokenFile` to choose the credential file.

#### Example

```console
aux4 slack bot info --appId A123
```

```json
{
  "name": "Build Bot",
  "appId": "A123",
  "botId": "B123",
  "userId": "U123",
  "workspace": "T123"
}
```
