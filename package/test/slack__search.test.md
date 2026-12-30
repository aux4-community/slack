# slack search

Part of the `core` group. Runs against an `aux4/mock` server that stubs
`search.messages`. Search is a user-token-only operation, so this file also
proves the command refuses to run when only a bot token is stored, and verifies
that the request is signed with the user token.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19109 2>/dev/null
pkill -f "19109" 2>/dev/null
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

## searching messages

### should call search.messages with the user token

```timeout
30000
```

```execute
aux4 mock start --port 19109 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19109 --method POST --path /search.messages --status 200 --body '{"ok":true,"query":"${body.query}","messages":{"total":1,"matches":[{"text":"found it","ts":"1700000001.000100","channel":{"id":"C123GENERAL"}}]}}'
aux4 slack search "from:me deploy" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19109/api >/dev/null
aux4 mock verify --port 19109 --method POST --path /search.messages --header "authorization=Bearer xoxp-test-user"
```

```expect:partial
verify ok
```

### should pass the query through

```timeout
30000
```

```execute
aux4 slack search "from:me deploy" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19109/api
```

```expect:partial
"query": "from:me deploy"
```

## without a user token

### should refuse to search with only a bot token

```timeout
30000
```

```execute
aux4 slack search "anything" --tokenFile bot-only.json --apiUrl http://127.0.0.1:19109/api
```

```error:partial
search requires a user token
```
