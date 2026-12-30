# slack bot uninstall

## confirm the exact app ID

```execute
TEST_MODE=uninstall go run fixture.go bot uninstall --appId A123 --workspace T123 --yes
```

```expect:partial
"uninstalled": true
```

## reject bot IDs

```execute
TEST_MODE=uninstall go run fixture.go bot uninstall --appId B123 --yes
```

```error:partial
Provide a Slack app ID
```

## reject a non-bot installation

```execute
TEST_CASE=notBot TEST_MODE=uninstall go run fixture.go bot uninstall --appId A123 --yes
```

```error:partial
Unexpected bot identity
```

## respect API authorization

```execute
TEST_CASE=denied TEST_MODE=uninstall go run fixture.go bot uninstall --appId A123 --yes
```

```error:partial
not_allowed
```

## cancel before calling Slack

```execute
printf 'n\n' | TEST_MODE=uninstall go run fixture.go bot uninstall --appId A123
```

```error:partial
User aborted
```
