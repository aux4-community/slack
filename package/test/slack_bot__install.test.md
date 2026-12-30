# slack bot install

## use existing app and remote manifest

```execute
TEST_MODE=install go run fixture.go bot install --appId A123 --workspace T123
```

```expect
{
  "appId": "A123",
  "workspace": "T123",
  "botToken": "xoxb-test",
  "botId": "B123",
  "userId": "U123"
}
```

## reject a mismatched configuration token

```execute
go run fixture.go bot install --appId A123 --workspace T456
```

```error:partial
different workspace
```

## refuse missing bot user

```execute
TEST_MODE=notBot go run fixture.go bot install --appId A123
```

```error:partial
without a bot user
```

## resume an approval in a separate process and isolate invalid state

```execute
TEST_MODE=split go run fixture.go
```

```expect
Hosted installation verified
```
