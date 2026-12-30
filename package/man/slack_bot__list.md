#### Description

List active bots visible to your current Slack login. The login needs `users:read`. The command reads all pages of `users.list` and uses `bots.info` when a bot ID is available but the profile lacks an app ID. The result can include apps that your developer account cannot delete.

Each entry has a name, `appId`, `botId` and `userId`. Missing app or bot IDs appear as `null`. Use the A-prefixed `appId` for deletion. A bot created with only `chat:write` cannot list users.

#### Usage

```console
aux4 slack bot list [--find <text>] [--as user|bot] [--tokenFile <path>]
```

Use `--find` for a case-insensitive substring match on the bot's name, handle or IDs. Use `--as` to require a matching login and `--tokenFile` to choose a credential file.

#### Example

```console
aux4 slack bot list --find build
```

```json
{
  "bots": [
    {
      "name": "Build Bot",
      "appId": "A123",
      "botId": "B123",
      "userId": "U123"
    }
  ]
}
```
