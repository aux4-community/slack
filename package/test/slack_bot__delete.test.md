# slack bot delete

## confirm the exact app ID

```execute
go run fixture.go bot delete --appId A123 --workspace T123 --yes
```

```expect:partial
"deleted": true
```

## reject bot IDs

```execute
go run fixture.go bot delete --appId B123 --yes
```

```error:partial
Provide a Slack app ID
```

## block apps with no bot

```execute
TEST_MODE=notBot go run fixture.go bot delete --appId A123 --yes
```

```error:partial
without a bot user
```

## respect API authorization

```execute
TEST_MODE=denied go run fixture.go bot delete --appId A123 --yes
```

```error:partial
not_allowed
```

## cancel before calling Slack

```execute
printf 'n\n' | go run fixture.go bot delete --appId A123
```

```error:partial
User aborted
```
