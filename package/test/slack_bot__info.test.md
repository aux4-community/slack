# slack bot info

```file:lookup.json
{
  "userToken": "xoxp-lookup"
}
```


## match an exact app ID on the second page

```execute
TEST_MODE=lookup go run fixture.go bot info --appId A12 --tokenFile lookup.json
```

```expect
{
  "name": "Build",
  "appId": "A12",
  "botId": "B12",
  "userId": "U12",
  "workspace": "T42"
}
```

## look up a bot ID directly without listing the directory

```execute
DIRECT=yes TEST_MODE=lookup go run fixture.go bot info --botId B12 --tokenFile lookup.json
```

```expect
{
  "name": "Build",
  "appId": "A12",
  "botId": "B12",
  "userId": "U12",
  "workspace": "T42"
}
```

## reject ambiguous input

```execute
aux4 slack bot info --appId A12 --botId B12 --tokenFile lookup.json
```

```error:partial
Provide exactly one
```

## explain missing app

```execute
TEST_MODE=lookup go run fixture.go bot info --appId A999 --tokenFile lookup.json
```

```error:partial
No active bot found for A999 in T42
```
