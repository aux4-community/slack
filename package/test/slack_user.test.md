# slack user

Part of the `core` group. Runs against an `aux4/mock` server.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19316 2>/dev/null
pkill -f "19316" 2>/dev/null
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

### should list workspace members

```timeout
30000
```

```execute
aux4 mock start --port 19316 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19316 --method POST --path /users.list --status 200 --body '{"ok":true,"members":[{"id":"U0USER","name":"sally","real_name":"Sally Ride","profile":{"display_name":"sallyr","real_name":"Sally Ride","email":"sally@acme.com"}},{"id":"U0DEV","name":"devon","real_name":"Devon Green","profile":{"display_name":"dev","real_name":"Devon Green","email":"devon@acme.com"}}]}'
aux4 mock stub --port 19316 --method POST --path /users.info --status 200 --body '{"ok":true,"user":{"id":"U0USER","name":"sally","real_name":"Sally Ride","profile":{"display_name":"sallyr","real_name":"Sally Ride"}}}'
aux4 mock stub --port 19316 --method POST --path /users.lookupByEmail --status 200 --body '{"ok":true,"user":{"id":"U0USER","name":"sally","profile":{"email":"sally@acme.com"}}}'
aux4 slack user list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19316/api
```

```expect:partial
"name": "sally"
```

### should filter users with --find

```timeout
30000
```

```execute
aux4 slack user list --find dev --tokenFile slack-token.json --apiUrl http://127.0.0.1:19316/api
```

```expect:partial
"id": "U0DEV"
```

## info

### should call users.info with the given ID

```timeout
30000
```

```execute
aux4 slack user info U0USER --tokenFile slack-token.json --apiUrl http://127.0.0.1:19316/api
aux4 mock verify --port 19316 --method POST --path /users.info --body-contains '"user":"U0USER"'
```

```expect:partial
"id": "U0USER"
```

### should look up a user by email

```timeout
30000
```

```execute
aux4 slack user info --email sally@acme.com --tokenFile slack-token.json --apiUrl http://127.0.0.1:19316/api
```

```expect:partial
"id": "U0USER"
```

### should require an ID or an email

```timeout
30000
```

```execute
aux4 slack user info --tokenFile slack-token.json --apiUrl http://127.0.0.1:19316/api
```

```error:partial
a user ID (positional) or an --email is required
```
