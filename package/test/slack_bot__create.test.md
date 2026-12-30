# slack bot create

```file:existing.json
{
  "userToken": "unchanged"
}
```

## return a prefilled link without a configuration token

```execute
TEST_MODE=link go run fixture.go bot create --name "Build Bot"
```

```expect:partial
https://api.slack.com/apps?new_app=1&manifest_json=
```

## return a bot token after OAuth without changing the login

```execute
TEST_MODE=oauth SLACK_BOT_TOKEN=xoxb-unrelated go run fixture.go bot create --name "Build Bot"
```

```expect:partial
"botToken": "xoxb-test"
```

## return installation instructions for a newly created app

```execute
TEST_MODE=url go run fixture.go bot create --name "Build Bot" --icon https://example.org/icon.png
```

```expect
{
  "appId": "A123",
  "workspace": "T123",
  "created": true,
  "installationRequired": true,
  "installUrl": "https://api.slack.com/apps/A123/oauth",
  "signingSecret": "signature"
}
```

## reject insecure event endpoints

```execute
go run fixture.go bot create --eventsUrl http://example.org/events --events app_mention
```

```error:partial
--eventsUrl requires an HTTPS URL
```

## explain missing scopes

```execute
go run fixture.go bot create --eventsUrl https://example.org/events --events message.im
```

```error:partial
message.im requires im:history
```

## refuse to overwrite the active login

```execute
go run fixture.go bot create --credentialsFile existing.json
```

```error:partial
Choose a new --credentialsFile
```

## submit the complete Support manifest to the API

```execute
TEST_MODE=support go run fixture.go bot create --name Support --scopes chat:write,app_mentions:read,im:history,users:read
```

```expect:partial
"created": true
```

## handle declined approval without claiming an installation

```execute
TEST_MODE=oauth TEST_CASE=denied go run fixture.go bot create --name "Build Bot"
```

```error:partial
Slack authorization declined or expired
```

## refuse a grant from a different app

```execute
TEST_MODE=oauth TEST_CASE=wrongApp go run fixture.go bot create --name "Build Bot"
```

```error:partial
unexpected app or workspace
```

## authorize through a hosted callback and save the bot automatically

```execute
TEST_MODE=automatic go run fixture.go
```

```expect
Saved verified bot without changing login
```

## resume by app ID without passing a credentials path

```execute
TEST_MODE=resume go run fixture.go
```

```expect
Saved verified bot without changing login
```

## register a loopback redirect and save the bot without launching a browser

```execute
TEST_MODE=loopback go run fixture.go
```

```expect
Saved verified bot without changing login
```
