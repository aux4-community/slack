# community/slack

Slack Web API client — send and read messages, DMs, channels, and files, as a user or a bot, from the command line.

- [aux4 hub](https://hub.aux4.io/r/public/packages/community/slack)
- [README.md](./package/README.md)

## Development

Run `aux4 build` to compile the native adapter for each platform. For local development, run `go build -o package/aux4-slack .` and use a matching checkout of aux4/curl and aux4/oauth. Run `go test ./...` at the repository root and `aux4 test run --group core` inside `package/test`. Only maintainers building the adapter or running its tests need Go.

Build release archives from a clean checkout. Remove any local `package/aux4-slack` development binary or symlink before packaging so it cannot override the platform binaries in `package/dist`. Run `aux4 aux4 pkger build ./package` from the repository root after `aux4 build`.

## Bot lifecycle integration test

Supply SLACK_CONFIG_TOKEN for a disposable workspace and set SLACK_CALLBACK_URL to the deployed hosted callback sharing this command’s OAuth session store. Approve both OAuth installations in your browser. Run from the repository root. This test creates a new app, updates, uninstalls and reinstalls it, then permanently deletes that test app. Its temporary private credentials are removed after cleanup. Keep the app ID printed during cleanup if Slack denies deletion.

```console
SLACK_TEST_LIVE=yes SLACK_TEST_WORKSPACE=T123 go test -count=1 -v ./integration
```

Set `SLACK_TEST_ICON` to a public HTTPS image URL or an absolute image path to include icon changes. The routine test suite uses simulated Slack responses and skips this live test.
