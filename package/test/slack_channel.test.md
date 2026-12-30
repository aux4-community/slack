# slack channel

Part of the `core` group. Runs against an `aux4/mock` server that stubs the
`conversations.*` and `users.list` endpoints.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19312 2>/dev/null
pkill -f "19312" 2>/dev/null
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

### should list channels

```timeout
30000
```

```execute
aux4 mock start --port 19312 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19312 --method POST --path /conversations.list --status 200 --body '{"ok":true,"channels":[{"id":"C123GENERAL","name":"general","is_channel":true},{"id":"C123RANDOM","name":"random","is_channel":true}],"response_metadata":{"next_cursor":""}}'
aux4 mock stub --port 19312 --method POST --path /conversations.info --status 200 --body '{"ok":true,"channel":{"id":"C123GENERAL","name":"general","is_channel":true}}'
aux4 mock stub --port 19312 --method POST --path /conversations.join --status 200 --body '{"ok":true,"channel":{"id":"C123GENERAL","name":"general","is_channel":true}}'
aux4 mock stub --port 19312 --method POST --path /conversations.members --status 200 --body '{"ok":true,"members":["U0USER","U0DEV"],"response_metadata":{"next_cursor":""}}'
aux4 mock stub --port 19312 --method POST --path /users.list --status 200 --body '{"ok":true,"members":[{"id":"U0USER","name":"sally","real_name":"Sally Ride","profile":{"display_name":"sallyr","real_name":"Sally Ride"}},{"id":"U0DEV","name":"devon","real_name":"Devon Green","profile":{"display_name":"dev","real_name":"Devon Green"}}]}'
aux4 slack channel list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api
```

```expect:partial
"name": "general"
```

### should filter channels with --find

```timeout
30000
```

```execute
aux4 slack channel list --find random --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api | grep -c "general" || true
```

```expect
0
```

## info

### should resolve #general and call conversations.info

```timeout
30000
```

```execute
aux4 slack channel info "#general" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api
aux4 mock verify --port 19312 --method POST --path /conversations.info --body-contains '"channel":"C123GENERAL"'
```

```expect:partial
"id": "C123GENERAL"
```

## join

### should join a channel

```timeout
30000
```

```execute
aux4 slack channel join C123GENERAL --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api
```

```expect:partial
"is_channel": true
```

## members

### should enrich member IDs with names

```timeout
30000
```

```execute
aux4 slack channel members "#general" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api
```

```expect:partial
"real_name": "Devon Green"
```

### should keep raw IDs with --ids

```timeout
30000
```

```execute
aux4 slack channel members "#general" --ids true --tokenFile slack-token.json --apiUrl http://127.0.0.1:19312/api
```

```expect:partial
"members": [
    "U0USER",
    "U0DEV"
  ]
```
