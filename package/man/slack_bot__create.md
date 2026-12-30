#### Description

### Create directly with the API

Generate an app configuration access token for the workspace at [Your Apps](https://api.slack.com/apps). Supply it as `SLACK_CONFIG_TOKEN` through your secret store. This short-lived developer credential is separate from your messaging identity. Replace it when it expires. Use `--workspace` to check the workspace ID before making changes.

```console
aux4 slack bot create --name Support --scopes chat:write,app_mentions:read,im:history,users:read
```

By default the app requests only `chat:write`. On a local machine, the CLI registers `http://localhost:9876/callback` and prints a Slack authorization link. Keep the command running, open the link on the same computer and approve the app in Slack within five minutes. The CLI does not launch the browser. The listener accepts the matching redirect on loopback only and displays the authentication result after the token exchange. Check the CLI for the installation result. No local certificate, token entry or copy step is needed.

The CLI exchanges the code over HTTPS, verifies the workspace and app, then saves the installation token alongside the client credentials in `~/.oauth/slack-apps/<appId>.json`. This leaves the active login unchanged. If the port is busy, free it and resume with `aux4 slack bot install --appId <appId>`. Reuse `--credentialsFile` on subsequent commands if you chose a custom path. Creating an app again produces a different app ID.

### Hosted approval on aux4 Cloud

Deploy the package with `aux4/api` and set `SLACK_CALLBACK_URL` to the public HTTPS URL of its `GET /api/slack/oauth/callback` route. The platform handles TLS. The callback and provisioning commands must use the same isolated `aux4/oauth` session store. Use the same Cloud sync scope across instances, or the same protected `CLOUD_STATE_DIR` on a single machine. Only the short-lived authorization code or denial goes into this store. Keep callback query strings and authorization URLs out of logs.

With this URL configured, creation registers the redirect, opens Slack and waits up to five minutes for approval. Slack returns the code to the hosted route. The command exchanges it directly with Slack, checks the app, workspace and bot identity, and returns `botToken` plus the app and bot IDs. The active login stays unchanged.

For a Cloud UI, use two short commands with the same private, persistent credentials file. Use a unique file for each app and isolate each customer's files. The file contains the app secret and must remain on the trusted server.

```console
aux4 slack bot create --name Support --credentialsFile ./support.json --wait false
# Open authorizeUrl in the user's browser. After approval, use the returned appId.
aux4 slack bot install --appId A123 --credentialsFile ./support.json --wait false
```

Before approval, installation returns the pending URL. After approval, it returns the token and updates the file. If approval expires, restart installation with the same file. Existing apps keep their other redirect URLs. With `--wait false` or a Cloud state directory and no hosted callback, the command returns the Slack settings link for manual installation.

**Protect command output.** The command prints the full bot token after installation. The credentials file uses mode 0600. On Cloud it defaults to `$CLOUD_STATE_DIR/slack-apps/<appId>.json`. Use `--credentialsFile` to choose a new private path outside your repository. Keep the file for reinstallation or uninstall. Never send these values to shared logs.

### Optional manual creation

```console
aux4 slack bot create --form true --name Support
```

Fill out the local form, review the manifest and click **Continue to Slack**. Choose a workspace, review permissions and click **Create**. Add an icon in **Basic Information**. Under **OAuth & Permissions**, install the app and save its Bot User OAuth Token in a secret store. Workspace policy may require approval.

Without `--form true` or a configuration token, the command returns a [prefilled Slack link](https://docs.slack.dev/app-manifests/) for use in a web interface. The result has `created: false` until you create the app yourself. The manifest is in the link, so never include secrets in it. The form opens locally and does not receive credentials from Slack.

#### Usage

```console
aux4 slack bot create [--form true] [--wait false] [--name <name>] [--scopes <csv>] [--eventsUrl <https-url>] [--events <csv>] [--icon <path-or-url>] [--workspace <id>] [--credentialsFile <path>]
```

Use `--appId` to resume an existing installation. Use `bot update` for edits.
