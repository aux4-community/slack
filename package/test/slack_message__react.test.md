# slack message react

Part of the `core` group. Runs against an `aux4/mock` server. Reactions are
shared message commands, reachable via both channel (`--channel`) and DM
(`--users`) entry points. `reactions.add` / `reactions.remove` return the bare
`{ok:true}` Slack sends, so this file verifies the emoji reached the API in the
outgoing request rather than in the response body.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19315 2>/dev/null
pkill -f "19315" 2>/dev/null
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

## add

### should add a reaction to a channel message

```timeout
30000
```

```execute
aux4 mock start --port 19315 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19315 --method POST --path /conversations.open --status 200 --body '{"ok":true,"channel":{"id":"D123DM"}}'
aux4 mock stub --port 19315 --method POST --path /reactions.add --status 200 --body '{"ok":true}'
aux4 mock stub --port 19315 --method POST --path /reactions.remove --status 200 --body '{"ok":true}'
aux4 mock stub --port 19315 --method POST --path /reactions.get --status 200 --body '{"ok":true,"type":"message","channel":"C123GENERAL","message":{"ts":"1700000001.000100","reactions":[{"name":"thumbsup","count":2,"users":["U0USER","U0DEV"]}]}}'
aux4 slack channel message react add --channel C123GENERAL --ts 1700000001.000100 --emoji thumbsup --tokenFile slack-token.json --apiUrl http://127.0.0.1:19315/api >/dev/null
aux4 mock verify --port 19315 --method POST --path /reactions.add --body-contains '"name":"thumbsup"' --body-contains '"channel":"C123GENERAL"'
```

```expect:partial
verify ok
```

### should add a reaction to a DM message via --users

```timeout
30000
```

```execute
aux4 slack dm message react add --users U012ABC --ts 1700000001.000100 --emoji eyes --tokenFile slack-token.json --apiUrl http://127.0.0.1:19315/api >/dev/null
aux4 mock verify --port 19315 --method POST --path /reactions.add --body-contains '"name":"eyes"' --body-contains '"channel":"D123DM"'
```

```expect:partial
verify ok
```

## list

### should list the reactions on a message

```timeout
30000
```

```execute
aux4 slack channel message react list --channel C123GENERAL --ts 1700000001.000100 --tokenFile slack-token.json --apiUrl http://127.0.0.1:19315/api
```

```expect:partial
"count": 2
```

## remove

### should remove a reaction

```timeout
30000
```

```execute
aux4 slack channel message react remove --channel C123GENERAL --ts 1700000001.000100 --emoji thumbsup --tokenFile slack-token.json --apiUrl http://127.0.0.1:19315/api >/dev/null
aux4 mock verify --port 19315 --method POST --path /reactions.remove --body-contains '"name":"thumbsup"'
```

```expect:partial
verify ok
```

## missing timestamp

### should require --ts

```timeout
30000
```

```execute
aux4 slack channel message react add --channel C123GENERAL --emoji thumbsup --tokenFile slack-token.json --apiUrl http://127.0.0.1:19315/api
```

```error:partial
the message timestamp (--ts) is required
```
