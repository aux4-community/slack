# slack dm

Part of the `core` group. Runs against an `aux4/mock` server. Covers the DM
container commands (`list`, `open`); DM message operations are covered under the
shared message profile.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19313 2>/dev/null
pkill -f "19313" 2>/dev/null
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

## list

### should list im and mpim conversations

```timeout
30000
```

```execute
aux4 mock start --port 19313 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19313 --method POST --path /conversations.list --status 200 --body '{"ok":true,"channels":[{"id":"D123DM","is_im":true},{"id":"D111MPIM","is_mpim":true}],"response_metadata":{"next_cursor":""}}'
aux4 mock stub --port 19313 --method POST --path /conversations.open --status 200 --body '{"ok":true,"channel":{"id":"D123DM"}}'
aux4 slack dm list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19313/api >/dev/null
aux4 mock verify --port 19313 --method POST --path /conversations.list --body-contains '"types":"im,mpim"'
```

```expect:partial
verify ok
```

## open

### should open a DM and print its conversation ID

```timeout
30000
```

```execute
aux4 slack dm open --users U012ABC --tokenFile slack-token.json --apiUrl http://127.0.0.1:19313/api
```

```expect:partial
"id": "D123DM"
```

### should require user IDs

```timeout
30000
```

```execute
aux4 slack dm open --tokenFile slack-token.json --apiUrl http://127.0.0.1:19313/api
```

```error:partial
one or more user IDs (--users, comma-separated) are required
```
