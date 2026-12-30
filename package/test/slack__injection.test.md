# slack command injection

Regression test for shell injection through user-supplied arguments. Because the
`.aux4` commands pass every user value through `values()` (shell-escaped) to the
Slack command handler, a quote-bearing channel or message text must reach the library as
literal data and can never break out to run a shell command. The marker file
must never be created. The `chat.postMessage` stub reflects the message text back
so the test can prove the injected string travelled as inert data.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
rm -f /tmp/AUX4_INJ_slack
```

```afterAll
aux4 mock stop --port 19112 2>/dev/null
pkill -f "19112" 2>/dev/null
rm -f /tmp/AUX4_INJ_slack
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

## with a quote-bearing channel

### should not execute an injected command

```timeout
30000
```

```execute
aux4 slack channel message post --text "hi" --channel "x'; touch /tmp/AUX4_INJ_slack; echo '" --tokenFile slack-token.json --apiUrl http://127.0.0.1:1/api </dev/null; test -f /tmp/AUX4_INJ_slack && echo VULNERABLE || echo SAFE
```

```expect:partial
SAFE
```

## with quote-bearing message text

### should pass the text through as literal data

```timeout
30000
```

```execute
aux4 mock start --port 19112 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19112 --method POST --path /chat.postMessage --status 200 --body '{"ok":true,"channel":"${body.channel}","ts":"1700000001.000100","message":{"text":"${body.text}"}}'
aux4 slack channel message post --text "x'; touch /tmp/AUX4_INJ_slack; echo '" --channel C123GENERAL --tokenFile slack-token.json --apiUrl http://127.0.0.1:19112/api
```

```expect:partial
touch /tmp/AUX4_INJ_slack
```

### should not have created the marker file

```timeout
30000
```

```execute
test -f /tmp/AUX4_INJ_slack && echo VULNERABLE || echo SAFE
```

```expect:partial
SAFE
```
