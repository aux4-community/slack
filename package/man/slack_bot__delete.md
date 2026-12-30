#### Description

Permanently delete the entire Slack app and its bot across all installations. The command asks for confirmation. Use the A-prefixed app ID returned by `aux4 slack bot create` or `aux4 slack bot list`.

Set SLACK_CONFIG_TOKEN to an app configuration access token for the workspace. The command inspects the app manifest and refuses apps without a bot. Deleting the app invalidates its tokens and leaves the local login file unchanged.

#### Usage

```console
aux4 slack bot delete --appId <app-id> [--workspace <team-id>] [--yes]
```

The optional `--workspace` checks the authorized workspace. Deletion still affects the entire app. The `--yes` flag skips confirmation.

#### Example

```console
aux4 slack bot delete --appId A123
```

```json
{
  "appId": "A123",
  "workspace": "T123",
  "deleted": true
}
```
