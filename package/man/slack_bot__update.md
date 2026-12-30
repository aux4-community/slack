#### Description

Update an existing bot using SLACK_CONFIG_TOKEN. Use `--workspace` to check the authorized workspace. The command reads the current manifest and preserves unspecified settings. The name changes both the app name and the bot display name. Each supplied comma-separated list replaces the corresponding bot scopes or events. Include existing scopes you still need. Use `--events none` to remove bot subscriptions. Subscribing to `message.im` enables the Messages tab.

The first subscription needs both `--eventsUrl` and `--events`. Configure your HTTPS handler to answer Slack's verification challenge first. If `reinstallRequired` is true, run `aux4 slack bot install` for the changes to take effect.

Use a local square image or public HTTPS image URL for `--icon`, 512 to 2000 pixels per side. Slack applies icons via apps.icon.set. An icon-only update leaves the manifest unchanged. A combined update writes the manifest first. Retry only the icon if that upload fails.

#### Usage

```console
aux4 slack bot update --appId <id> [--workspace <team-id>] [--name <name>] [--scopes <csv>] [--eventsUrl <https-url>] [--events <csv|none>] [--icon <path-or-url>]
```

#### Example

```console
aux4 slack bot update --appId A123 --icon ./support.png
aux4 slack bot update --appId A123 --name "Support" --icon https://example.com/support.png
```
