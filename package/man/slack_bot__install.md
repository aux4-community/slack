#### Description

Use `SLACK_CONFIG_TOKEN` to retrieve the manifest. The CLI finds credentials saved by `bot create` by app ID. If you chose a custom path, pass the same `--credentialsFile`. Locally the command prints a Slack consent link and waits on `http://localhost:9876/callback`. Approve in Slack on the same computer. The CLI verifies and saves the bot token without replacing your active login.

Set `SLACK_CALLBACK_URL` for a hosted callback. Use `--wait false` with a hosted callback to return the authorization URL immediately and run the same command again after approval. Without app credentials, the command returns the Slack settings link.

**Standard output contains the full bot token.** If you created a private credentials file, pass the same file to verify the app and workspace, refresh the installation token and include the saved signing secret. Slack's install response alone does not supply the original signing secret.

#### Usage

```console
aux4 slack bot install --appId <id> [--workspace <team-id>] [--wait false] [--credentialsFile <existing-path>]
```

#### Example

```console
aux4 slack bot install --appId A123 --credentialsFile "$HOME/.oauth/support.json"
```
