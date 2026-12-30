# slack bot update

```file:local.png
test-image
```

## preserve other manifest fields and request reinstall

```execute
TEST_MODE=sync go run fixture.go bot update --appId A123 --name "New Bot" --scopes chat:write,im:history --events message.im --eventsUrl https://example.org/events
```

```expect:partial
"reinstallRequired": true
```

## upload a local icon

```execute
TEST_MODE=local go run fixture.go bot update --appId A123 --icon local.png
```

```expect:partial
"updated": true
```

## reject empty edits

```execute
go run fixture.go bot update --appId A123
```

```error:partial
Supply a name
```

## detect API icon upload failure

```execute
TEST_MODE=bad go run fixture.go bot update --appId A123 --icon local.png
```

```error:partial
invalid_icon_size
```
