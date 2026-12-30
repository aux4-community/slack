# slack auth

Part of the `core` group. Exercises the paste login mode and status against an
`aux4/mock` server that stubs Slack's `auth.test`. Hosted approval uses a simulated provider and the real session store.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19311 2>/dev/null
pkill -f "19311" 2>/dev/null
rm -f login-out.json
```

## login (paste mode)

### should validate and store a bot token

```timeout
30000
```

```execute
aux4 mock start --port 19311 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19311 --method POST --path /auth.test --status 200 --body '{"ok":true,"url":"https://acme.slack.com/","team":"Acme","team_id":"T123ACME","user":"sally","user_id":"U0USER"}'
aux4 mock stub --port 19311 --method POST --path /auth.test --when-header "authorization=Bearer xoxb-test-bot" --status 200 --body '{"ok":true,"team":"Acme","team_id":"T123ACME","user_id":"U0BOT","bot_id":"B0BOT"}'
aux4 slack auth login --botToken xoxb-test-bot --tokenFile login-out.json --apiUrl http://127.0.0.1:19311/api
```

```expect:partial
Stored bot token in login-out.json
```

### should send the bot token to auth.test as a bearer credential

```timeout
30000
```

```execute
aux4 mock verify --port 19311 --method POST --path /auth.test --header "authorization=Bearer xoxb-test-bot"
```

```expect:partial
verify ok
```

### should reject simultaneous login

```execute
aux4 slack auth login --userToken xoxp-test-user --botToken xoxb-test-bot --tokenFile login-out.json
```

```error:partial
provide only one Slack token
```

### should preserve the previous login after a failed switch

```execute
aux4 slack me --as user --tokenFile login-out.json
```

```error:partial
Logged in as bot
```

### should write the token file with 0600 permissions

```timeout
30000
```

```execute
aux4 slack auth login --userToken xoxp-test-user --tokenFile login-out.json --apiUrl http://127.0.0.1:19311/api >/dev/null
stat -f "%Lp" login-out.json 2>/dev/null || stat -c "%a" login-out.json
```

```expect:partial
600
```

### should explain both modes when no credentials are given

```timeout
30000
```

```execute
aux4 slack auth login --as user --tokenFile login-out.json --apiUrl http://127.0.0.1:19311/api
```

```error:partial
provide --clientId and --clientSecret for OAuth, or --userToken/--botToken
```

### should remove the previous bot on user login

```execute
aux4 slack me --as bot --tokenFile login-out.json
```

```error:partial
Logged in as user
```

## status

```file:legacy.json
{
  "userToken": "xoxp-test-user",
  "botToken": "xoxb-test-bot"
}
```

### should reject legacy files without choosing an identity

```execute
aux4 slack auth status --tokenFile legacy.json
```

```error:partial
contains both Slack identities
```


### should show the team and mask the tokens

```timeout
30000
```

```execute
aux4 slack auth status --tokenFile login-out.json --apiUrl http://127.0.0.1:19311/api
```

```expect:partial
Team: Acme (T123ACME)
```

### should hint to log in when there is no token

```timeout
30000
```

```execute
aux4 slack auth status --tokenFile ./no-such-dir/slack.json --apiUrl http://127.0.0.1:19311/api
```

```expect:partial
Not logged in
```

## logout

### should report when there is nothing to remove

```timeout
30000
```

```execute
aux4 slack auth logout --tokenFile ./no-such-dir/slack.json
```

```expect:partial
No stored Slack credentials to remove.
```

## OAuth identity selection


### should request and save just the bot grant

```execute
EXPECT_IDENTITY=bot TEST_MODE=login go run fixture.go auth login --as bot --clientId mock --clientSecret mock
```

```expect:partial
Stored bot token
```

### should replace the bot grant with just the default user grant

```execute
EXPECT_IDENTITY=user TEST_MODE=login go run fixture.go auth login --clientId mock --clientSecret mock
```

```expect:partial
Stored user token
```
