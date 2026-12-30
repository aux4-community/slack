# community/slack

Slack Web API client for the command line. Post and read messages, work with channels and DMs, list and look up users, search, upload and download files, and add reactions — acting either as **you** (a user token) or as **your app** (a bot token).

## Installation

```console
aux4 aux4 pkger install community/slack
```

Installation includes the native Slack adapter for your platform. It handles Slack manifests, credentials, file transfers and directory lookups. You do not need a Go toolchain to run the commands.

Use versions of `aux4/curl` and `aux4/oauth` that provide `aux4 curl form`, `aux4 curl request --headerFile`, `aux4 oauth begin`, `aux4 oauth complete` and `aux4 oauth session callback`. Standard Web API commands pipe their form fields and authorization header to `aux4 curl form`. The hosted callback delegates directly to `aux4 oauth session callback`.

## Create a Slack bot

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

For a Cloud UI, use two short commands with the same private, persistent credentials file. Keep the adjacent `.pending` file in the same protected location until approval completes. Use a unique file for each app and isolate each customer's files. The file contains the app secret and must remain on the trusted server.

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

### Connect an event handler

For `aux4/slackbot`, configure its bot token and signing secret from creation or Basic Information, and start the handler before registering the webhook. Slack sends a verification challenge. The handler must answer it and verify Slack signatures. Replace the example URL and app ID below.

```console
aux4 slack bot update --appId A123 \
  --eventsUrl https://example.com/slack/support/events \
  --events app_mention,message.im
aux4 slack bot install --appId A123 --credentialsFile "$HOME/.oauth/support.json"
```

If the HTTPS endpoint is ready to answer the challenge at creation time, include `--eventsUrl` and `--events` directly in `bot create`. New bots with `im:history` have a writable Messages tab. Subscribe to `message.im` and connect a running handler to process incoming messages automatically. Use `--events none` to remove bot subscriptions. A supplied scope or event list replaces the old list. Include all permissions the bot still needs.

Reinstall whenever `bot update` returns `reinstallRequired: true`. OAuth installation prints the current token and refreshes the private file. Update your running service if its token changes.

### Change an icon or name

```console
aux4 slack bot update --appId A123 --name "Support Desk" --icon https://example.com/support.png
```

API creation and updates accept a local image or public HTTPS URL. Slack fetches remote images directly. Use a square icon 512 to 2000 pixels per side. If the icon fails after creation, retry only the icon with the returned app ID.

### Uninstall from a workspace

```console
aux4 slack bot uninstall --appId A123 --credentialsFile "$HOME/.oauth/support.json"
```

The command asks for confirmation and revokes installation tokens. Supply the credentials file from a completed OAuth installation. The app remains available for reinstallation.

## Find, inspect and delete bots

```console
aux4 slack bot list
aux4 slack bot list --find "Build Bot"
```

Listing uses the current login and requires `users:read`. Results include active bots visible in the workspace, including apps you cannot delete. To inspect one bot, pass the app ID from creation or the bot ID from the directory.

```console
aux4 slack bot info --appId A123
aux4 slack bot info --botId B123
```

Each lookup returns the name, app ID, bot ID, user ID and workspace ID without changing your login or showing the token. It requires `users:read`. For deletion, use the A-prefixed `appId`.

```console
aux4 slack bot delete --appId A123
```

**Confirming permanently deletes the entire Slack app and its bot across all workspaces.** Slack checks your configuration token. The command verifies a bot user exists and leaves the local login file unchanged. The optional `--workspace` verifies the developer workspace. It does not limit the scope of deletion.

## Web API credentials for messaging and directory access

A Slack app is always required — there is no tokenless mode.

1. Go to the [Slack API apps page](https://api.slack.com/apps) and click **Create New App** → **From scratch**.
2. Pick a name and the workspace to install into.
3. Under **OAuth & Permissions**, add the scopes you need (see below) to **Bot Token Scopes** or **User Token Scopes**.
4. Register the deployed `SLACK_CALLBACK_URL` under **OAuth & Permissions** and copy the client ID and secret from **Basic Information**.
5. Alternatively, **Install to Workspace** and copy the **Bot User OAuth Token** (`xoxb-…`) or **User OAuth Token** (`xoxp-…`) directly, then store it with the paste login below.

### User token vs. bot token

- A **user token** (`xoxp-…`) acts as **you**. Messages appear from your account, and it is the only token that can `search` (the `search:read` scope is user-only).
- A **bot token** (`xoxb-…`) acts as **your app**. Messages appear from the bot, and it is subject to the bot's channel memberships.

Each token file holds **one identity**. Commands use the active login automatically. On API commands that accept `--as`, the flag requires a matching login and prevents accidental posts from another identity.

A successful login replaces the local credential. It does not revoke Slack grants. If an older file contains both tokens, log in again with the identity you want to keep. A failed login leaves the previous file unchanged.

### Required scopes

The default scopes requested during OAuth are:

- **Bot:** `chat:write`, `channels:read`, `channels:history`, `groups:read`, `groups:history`, `im:read`, `im:history`, `mpim:read`, `mpim:history`, `users:read`, `files:read`, `reactions:write`, `channels:join`
- **User:** `chat:write`, `channels:read`, `channels:history`, `groups:history`, `im:read`, `im:history`, `mpim:history`, `users:read`, `files:read`, `search:read`, `reactions:write`

Override them with `--scopes` (bot) and `--userScopes` (user), both comma-separated. `search:read` is only valid on a user token.

## Login

For Web API commands, choose one of the following methods.

### Hosted OAuth (browser)

Set `SLACK_CALLBACK_URL` to the hosted HTTPS callback registered in Slack. The callback and command must share the OAuth session store.

```console
aux4 slack auth login --as bot --clientId YOUR_CLIENT_ID --clientSecret YOUR_CLIENT_SECRET
```

### Existing token

Supply one of `--userToken` or `--botToken`, or set only its corresponding environment variable. The package verifies the identity with `auth.test` before saving it.

```console
aux4 slack auth login --userToken xoxp-...
```

## Token storage

Tokens are stored in a JSON file, by default `~/.aux4.config/.oauth/slack.json` (override with `--tokenFile` or the `AUX4_SLACK_TOKEN_FILE` environment variable), written with `0600` permissions. The file holds the team, one token, its identity, and the granted scopes. `aux4 slack auth status` masks tokens (for example `xoxb-…abcd`) and never prints them in full.

## Command structure

Commands are organized into target-scoped groups: `auth`, `bot`, `channel`, `dm`, `user`, `usergroup`, and `file`, plus the flat `me` and `search`.

Message operations (`post`, `reply`, `read`, `replies`, `update`, `delete`, `react`) are defined **once** under a shared `message` group and reached from both entry points:

- `aux4 slack channel message <command> --channel <channel> …`
- `aux4 slack dm message <command> --users <ids> …`

Every message and reaction command targets a conversation with **either** `--channel` (a channel ID, `#name`, or conversation ID) **or** `--users` (comma-separated user IDs, opened as a DM). At least one is required.

## Quick Start

```console
# Authenticate (browser)
aux4 slack auth login --clientId YOUR_CLIENT_ID --clientSecret YOUR_CLIENT_SECRET

# Post a message to a channel (by #name or ID)
aux4 slack channel message post --channel "#general" --text "Hello from aux4!"

# Read the latest messages
aux4 slack channel message read --channel "#general" --limit 10

# Send a direct message (same command, --users targeting)
aux4 slack dm message post --users U012ABC --text "Ping!"

# React to a message
aux4 slack channel message react add --channel "#general" --ts 1700000001.000100 --emoji thumbsup

# Search your messages (user token only)
aux4 slack search "from:me deploy"

# Switch the active login before posting as the bot
aux4 slack auth login --as bot --clientId YOUR_CLIENT_ID --clientSecret YOUR_CLIENT_SECRET
aux4 slack channel message post --channel "#ops" --text "Deploy finished" --as bot
```

## Channels

Anywhere a `--channel` is accepted you may pass either a channel ID (`C…`, `G…`, `D…`) or a `#name`. A `#name` is resolved to its ID automatically via `conversations.list`.

## Environment Variables

| Variable | Description |
|----------|-------------|
| `SLACK_CALLBACK_URL` | Hosted HTTPS callback for bot provisioning and Web API OAuth |
| `SLACK_CONFIG_TOKEN` | Workspace app configuration access token for management |
| `SLACK_USER_TOKEN` | User token (`xoxp-…`) for paste login |
| `SLACK_BOT_TOKEN` | Bot token (`xoxb-…`) for paste login |
| `SLACK_CLIENT_ID` | Slack app client ID for hosted OAuth |
| `SLACK_CLIENT_SECRET` | Slack app client secret for hosted OAuth |
| `AUX4_SLACK_TOKEN_FILE` | Path to the token store (default `~/.aux4.config/.oauth/slack.json`) |
| `SLACK_API_URL` | Slack Web API base URL (default `https://slack.com/api`) |

## Commands

Use `aux4 slack auth status` to check the current identity.

### `aux4 slack bot`

- [`update`](man/slack_bot__update.md) — Change the name, icon, scopes or events.
- [`install`](man/slack_bot__install.md) — Install or reinstall a bot.
- [`uninstall`](man/slack_bot__uninstall.md) — Remove an installation while preserving the app.
- [`create`](man/slack_bot__create.md) — Prepare a Slack creation link or create a bot via the API.
- [`list`](man/slack_bot__list.md) — Find active workspace bots by name or ID.
- [`info`](man/slack_bot__info.md) — Look up one bot by app or bot ID.
- [`delete`](man/slack_bot__delete.md) — Permanently delete a bot and its app after confirmation.

### `aux4 slack auth`

- `login` — Authenticate via hosted OAuth (`--clientId`/`--clientSecret`) or store one existing token (`--userToken`/`--botToken`).
- `logout` — Remove the stored token file.
- `status` — Show the team, the active identity, its masked token and its `auth.test` result.

### `aux4 slack me` and `aux4 slack search`

- `aux4 slack me` — Show your identity (`auth.test` plus `users.info`).
- `aux4 slack search <query> [--count <n>]` — Search messages. **Requires a user token** (`search:read` is user-only).

### `aux4 slack channel`

- `list [--types <types>] [--limit <n>] [--find <query>]` — List channels.
- `info <channel>` — Show channel information.
- `join <channel>` — Join a public channel.
- `members <channel> [--ids <true|false>]` — List a channel's members, enriched with names (`--ids true` for raw IDs).
- `message …` — The shared message commands, targeting this channel (see below).

### `aux4 slack dm`

- `list [--limit <n>]` — List your open direct message conversations.
- `open --users <ids>` — Open a DM conversation and print its conversation ID.
- `message …` — The shared message commands, targeting a DM (see below).

### `aux4 slack channel message` / `aux4 slack dm message` (shared)

The same commands are reached from both entry points. Target with `--channel` or `--users`.

- `post --text [--thread <ts>] [--broadcast here|channel|everyone] [--blocks <json>]` — Post a message.
- `reply --ts <ts> --text [--broadcast …]` — Reply in a thread.
- `read [--limit <n>]` — Read recent messages.
- `replies --ts <ts>` — Read all replies in a thread.
- `update --ts <ts> --text` — Edit a message.
- `delete --ts <ts>` — Delete a message (prompts for confirmation).
- `react add --ts <ts> --emoji <name>` — Add an emoji reaction.
- `react list --ts <ts>` — List the reactions on a message.
- `react remove --ts <ts> --emoji <name>` — Remove an emoji reaction.

`post`, `reply`, and `update` resolve people and channels mentioned in the text — see [Mentions, channel links, and broadcasts](#mentions-channel-links-and-broadcasts).

### `aux4 slack user`

- `list [--limit <n>] [--find <query>]` — List workspace users, or filter by a name/real-name/display-name substring.
- `info <userId>` or `info --email <addr>` — Show information about a user by ID or email.
- `profile get [--user <id>]` — Get a user's profile (defaults to your own).
- `profile set [--status <text>] [--emoji <:emoji:>] [--expiration <ts>]` — Set **your** Slack status (requires a user token).

### `aux4 slack usergroup`

- `list` — List the workspace's user groups (subteams).

### `aux4 slack file`

- `list [--channel <channel>] [--limit <n>]` — List files.
- `upload [--file <path> …] [--content <text>] [--filetype <type>] [--channel <channel>] [--title <title>] [--comment <text>] [--thread <ts>]` — Upload one or more files (repeat `--file`), an inline text snippet (`--content`), or piped stdin, as a single message.
- `download <fileId> --output <path>` — Download a file's contents to a local path.

## Mentions, channel links, and broadcasts

When you send text with `message post`, `message reply`, or `message update`, bare tokens in the message are resolved to Slack's link syntax before sending:

- **`@handle` → `<@USERID>`** — the handle is matched against the unique `name` field first, then a unique display or real name. A token that looks like an email (`@sally@acme.com`) is resolved with `users.lookupByEmail`. A handle that cannot be resolved is left as literal text and a warning is printed to stderr — the message still sends.
- **`#channel-name` → `<#CHANNELID>`** — resolved from the workspace channel list.
- **Already-formatted tokens** (`<@…>`, `<!…>`, `<#…>`) are never modified.

Add a channel-wide mention with `--broadcast` on `message post` and `message reply`:

| Value | Appends |
|-------|---------|
| `here` | `<!here>` |
| `channel` | `<!channel>` |
| `everyone` | `<!everyone>` |

```console
aux4 slack channel message post --channel "#ops" --text "shipping now, thanks @sally — details in #ops" --broadcast here
# sent text: shipping now, thanks <@U0USER> — details in <#C123OPS> <!here>
```

## Uploads and snippets

`file upload` attaches one or more files, an inline snippet, or piped stdin — all as a single message.

```console
# one file
aux4 slack file upload --file report.csv --channel "#ops"

# several files in one message, with a caption
aux4 slack file upload --file report.csv --file chart.png --channel "#ops" --comment "nightly numbers"

# inline code snippet
aux4 slack file upload --content "console.log('hi')" --filetype javascript --channel "#dev"

# snippet from a pipe, into a thread
cat query.sql | aux4 slack file upload --filetype sql --channel "#data" --thread 1700000001.000100
```

Repeat `--file` to attach multiple files; each is uploaded and then posted together in one message. `--file` and `--content` are mutually exclusive. `--title` applies to a single file/snippet only (multiple files keep their filenames). `--comment` sets the message text and `--thread` posts into a thread. `--filetype` (e.g. `text`, `javascript`, `python`, `markdown`, `sql`) sets the snippet's filename extension so Slack renders it inline with the right highlighting.
