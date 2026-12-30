# slack me

Part of the `core` group. Runs against an `aux4/mock` server that stubs
`auth.test` (a user variant and a bot variant, matched by the bearer token) and
`users.info`.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19103 2>/dev/null
pkill -f "19103" 2>/dev/null
```

```file:bot-only.json
{
  "botToken": "xoxb-test-bot"
}
```

```file:slack-token.json
{
  "team": {
    "id": "T123ACME",
    "name": "Acme"
  },
  "userToken": "xoxp-test-user",
  "scopes": {
    "bot": [],
    "user": []
  }
}
```

## showing my identity

### should combine auth.test and users.info as the user

```timeout
30000
```

```execute
aux4 mock start --port 19103 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19103 --method POST --path /auth.test --status 200 --body '{"ok":true,"team":"Acme","team_id":"T123ACME","user":"sally","user_id":"U0USER"}'
aux4 mock stub --port 19103 --method POST --path /auth.test --when-header "authorization=Bearer xoxb-test-bot" --status 200 --body '{"ok":true,"team":"Acme","team_id":"T123ACME","user":"acme-bot","user_id":"U0BOT","bot_id":"B0BOT"}'
aux4 mock stub --port 19103 --method POST --path /users.info --status 200 --body '{"ok":true,"user":{"id":"U0USER","name":"sally","real_name":"Sally Ride","profile":{"display_name":"sallyr","real_name":"Sally Ride","email":"sally@acme.com"}}}'
aux4 slack me --tokenFile slack-token.json --apiUrl http://127.0.0.1:19103/api
```

```expect:partial
"user_id": "U0USER"
```

### should look up the user profile

```timeout
30000
```

```execute
aux4 slack me --tokenFile slack-token.json --apiUrl http://127.0.0.1:19103/api
```

```expect:partial
"real_name": "Sally Ride"
```

## as the bot

### should report the bot identity

```timeout
30000
```

```execute
aux4 slack me --as bot --tokenFile bot-only.json --apiUrl http://127.0.0.1:19103/api
```

```expect:partial
"user_id": "U0BOT"
```

## bot with only chat permissions


### return the identity even without permission to read profiles

```execute
TEST_MODE=noProfile go run fixture.go me --as bot --tokenFile bot-only.json
```

```expect
{
  "auth": {
    "bot_id": "B12",
    "ok": true,
    "user_id": "U12"
  }
}
```
