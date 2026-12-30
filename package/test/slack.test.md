# slack integration

Live end-to-end checks against the real Slack Web API. They are in the gated
`integration` group and are skipped by default because they need a Slack app and
a stored token. To run them, log in first and then invoke this group explicitly:

```console
aux4 slack auth login --clientId "$SLACK_CLIENT_ID" --clientSecret "$SLACK_CLIENT_SECRET"
aux4 test run --group integration
```

## posting and reading

### should post a message to a real channel

```timeout
30000
```

```execute
aux4 slack channel message post --channel "#aux4-tests" --text "aux4 slack integration test"
```

```expect:partial
"ok": true
```

### should read the channel back

```timeout
30000
```

```execute
aux4 slack channel message read --channel "#aux4-tests" --limit 5
```

```expect:partial
"ok": true
```
