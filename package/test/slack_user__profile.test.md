# slack user profile

Part of the `core` group. Runs against an `aux4/mock` server. `profile set`
changes your own Slack status and therefore requires a user token.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19317 2>/dev/null
pkill -f "19317" 2>/dev/null
```

```file:slack-token.json
{
  "team": {
    "id": "T123ACME",
    "name": "Acme"
  },
  "userToken": "xoxp-test-user",
  "scopes": {
    "user": []
  }
}
```

```file:bot-only.json
{
  "team": {
    "id": "T123ACME",
    "name": "Acme"
  },
  "botToken": "xoxb-test-bot",
  "scopes": {
    "bot": []
  }
}
```

## get

### should get the current profile

```timeout
30000
```

```execute
aux4 mock start --port 19317 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19317 --method POST --path /users.profile.get --status 200 --body '{"ok":true,"profile":{"real_name":"Sally Ride","display_name":"sallyr","status_text":"Working remotely","status_emoji":":house:"}}'
aux4 mock stub --port 19317 --method POST --path /users.profile.set --status 200 --body '{"ok":true,"profile":{"status_text":"Working remotely","status_emoji":":house:"}}'
aux4 slack user profile get --tokenFile slack-token.json --apiUrl http://127.0.0.1:19317/api
```

```expect:partial
"display_name": "sallyr"
```

## set

### should set the status text and emoji

```timeout
30000
```

```execute
aux4 slack user profile set --status "Working remotely" --emoji ":house:" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19317/api
aux4 mock verify --port 19317 --method POST --path /users.profile.set --body-contains 'Working remotely'
```

```expect:partial
"status_text": "Working remotely"
```

### should require a status or emoji

```timeout
30000
```

```execute
aux4 slack user profile set --tokenFile slack-token.json --apiUrl http://127.0.0.1:19317/api
```

```error:partial
provide --status and/or --emoji
```

### should refuse to set a status with only a bot token

```timeout
30000
```

```execute
aux4 slack user profile set --status "hi" --tokenFile bot-only.json --apiUrl http://127.0.0.1:19317/api
```

```error:partial
profile set requires a user token
```
