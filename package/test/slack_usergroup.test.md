# slack usergroup

Part of the `core` group. Runs against an `aux4/mock` server.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19318 2>/dev/null
pkill -f "19318" 2>/dev/null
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

### should list the workspace user groups

```timeout
30000
```

```execute
aux4 mock start --port 19318 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19318 --method POST --path /usergroups.list --status 200 --body '{"ok":true,"usergroups":[{"id":"S123ENG","name":"Engineering","handle":"eng","user_count":2},{"id":"S123DES","name":"Design","handle":"design","user_count":1}]}'
aux4 slack usergroup list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19318/api
```

```expect:partial
"handle": "eng"
```

### should include the group name

```timeout
30000
```

```execute
aux4 slack usergroup list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19318/api
```

```expect:partial
"name": "Engineering"
```
