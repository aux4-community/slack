# slack message (shared)

Part of the `core` group. The message commands are defined once under the
`slack:message` profile and reached from both `slack channel message …` (with
`--channel`) and `slack dm message …` (with `--users`). This file proves both
entry points hit the same commands, and covers mention/#channel/broadcast
resolution and the read/reply/update/delete/replies operations against an
`aux4/mock` server. The `chat.postMessage`, `chat.update` and `chat.delete`
stubs reflect the request fields back so the composed text and target channel are
visible in the output.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19314 2>/dev/null
pkill -f "19314" 2>/dev/null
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
    "user": [],
    "bot": []
  }
}
```

## reachable via channel and dm entry points

### should post via `slack channel message post` with --channel

```timeout
30000
```

```execute
aux4 mock start --port 19314 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19314 --method POST --path /conversations.list --status 200 --body '{"ok":true,"channels":[{"id":"C123GENERAL","name":"general","is_channel":true}],"response_metadata":{"next_cursor":""}}'
aux4 mock stub --port 19314 --method POST --path /users.list --status 200 --body '{"ok":true,"members":[{"id":"U0USER","name":"sally","real_name":"Sally Ride","profile":{"display_name":"sallyr","real_name":"Sally Ride"}},{"id":"U0DEV","name":"devon","real_name":"Devon Green","profile":{"display_name":"dev","real_name":"Devon Green"}}]}'
aux4 mock stub --port 19314 --method POST --path /users.lookupByEmail --status 200 --body '{"ok":true,"user":{"id":"U0DEV","name":"devon"}}'
aux4 mock stub --port 19314 --method POST --path /conversations.open --status 200 --body '{"ok":true,"channel":{"id":"D123DM"}}'
aux4 mock stub --port 19314 --method POST --path /chat.postMessage --status 200 --body '{"ok":true,"channel":"${body.channel}","ts":"1700000001.000100","message":{"text":"${body.text}"}}'
aux4 mock stub --port 19314 --method POST --path /chat.update --status 200 --body '{"ok":true,"channel":"${body.channel}","ts":"${body.ts}","text":"${body.text}"}'
aux4 mock stub --port 19314 --method POST --path /chat.delete --status 200 --body '{"ok":true,"channel":"${body.channel}","ts":"${body.ts}"}'
aux4 mock stub --port 19314 --method POST --path /conversations.history --status 200 --body '{"ok":true,"messages":[{"type":"message","user":"U0USER","text":"hello world","ts":"1700000001.000100"},{"type":"message","user":"U0BOT","text":"beep boop","ts":"1700000000.000100"}],"has_more":false}'
aux4 mock stub --port 19314 --method POST --path /conversations.replies --status 200 --body '{"ok":true,"messages":[{"type":"message","user":"U0USER","text":"parent","ts":"1700000001.000100"},{"type":"message","user":"U0BOT","text":"a reply","ts":"1700000002.000100","thread_ts":"1700000001.000100"}]}'
aux4 slack channel message post --channel "#general" --text "hi" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"channel": "C123GENERAL"
```

### should post via `slack dm message post` with --users

```timeout
30000
```

```execute
aux4 slack dm message post --users U012ABC --text "hi" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"channel": "D123DM"
```

### should require a target when neither --channel nor --users is given

```timeout
30000
```

```execute
aux4 slack channel message post --text "orphan" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```error:partial
provide --channel
```

## mention, channel link, and broadcast resolution

### should resolve @handle, #channel, and append a broadcast

```timeout
30000
```

```execute
aux4 slack channel message post --channel C123GENERAL --text "hi @sally see #general" --broadcast here --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
hi <@U0USER> see <#C123GENERAL> <!here>
```

### should resolve an email mention via lookupByEmail

```timeout
30000
```

```execute
aux4 slack dm message post --users U012ABC --text "ping @devon@acme.com" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
ping <@U0DEV>
```

### should leave an unresolved handle literal and warn

```timeout
30000
```

```execute
aux4 slack channel message post --channel C123GENERAL --text "hey @nobody" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
hey @nobody
```

```error:partial
could not resolve mention @nobody
```

### should not rewrite an already-formatted raw mention

```timeout
30000
```

```execute
aux4 slack channel message post --channel C123GENERAL --text "raw <@U999>" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
raw <@U999>
```

## post as the bot

### should sign the request with the bot token

```timeout
30000
```

```execute
aux4 slack channel message post --channel C123OPS --text "deploy done" --as bot --tokenFile bot-only.json --apiUrl http://127.0.0.1:19314/api >/dev/null
aux4 mock verify --port 19314 --method POST --path /chat.postMessage --header "authorization=Bearer xoxb-test-bot" --body-contains '"channel":"C123OPS"'
```

```expect:partial
verify ok
```

## reply, read, replies, update, delete

### should reply in a thread

```timeout
30000
```

```execute
aux4 slack channel message reply --channel C123GENERAL --ts 1700000001.000100 --text "on it" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api >/dev/null
aux4 mock verify --port 19314 --method POST --path /chat.postMessage --body-contains '"thread_ts":"1700000001.000100"'
```

```expect:partial
verify ok
```

### should read channel history

```timeout
30000
```

```execute
aux4 slack channel message read --channel "#general" --limit 5 --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"text": "hello world"
```

### should read a DM's history via --users

```timeout
30000
```

```execute
aux4 slack dm message read --users U012ABC --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"has_more": false
```

### should read thread replies

```timeout
30000
```

```execute
aux4 slack channel message replies --channel C123GENERAL --ts 1700000001.000100 --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"text": "a reply"
```

### should update a message

```timeout
30000
```

```execute
aux4 slack channel message update --channel C123GENERAL --ts 1700000001.000100 --text "edited" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"text": "edited"
```

### should delete a message when confirmed

```timeout
30000
```

```execute
aux4 slack channel message delete --channel C123GENERAL --ts 1700000001.000100 --yes --tokenFile slack-token.json --apiUrl http://127.0.0.1:19314/api
```

```expect:partial
"ts": "1700000001.000100"
```
