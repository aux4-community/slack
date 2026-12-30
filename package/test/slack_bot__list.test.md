# slack bot list

```file:directory.json
{
  "userToken": "xoxp-directory"
}
```


## list active bots across pages and resolve missing app IDs

```execute
TEST_MODE=directory go run fixture.go bot list --tokenFile directory.json
```

```expect
{
  "bots": [
    {
      "name": "Build",
      "appId": "A1",
      "botId": "B1",
      "userId": "U1"
    },
    {
      "name": "release",
      "appId": "A2",
      "botId": "B2",
      "userId": "U2"
    }
  ]
}
```

## filter by app ID

```execute
TEST_MODE=directory go run fixture.go bot list --find a2 --tokenFile directory.json
```

```expect
{
  "bots": [
    {
      "name": "release",
      "appId": "A2",
      "botId": "B2",
      "userId": "U2"
    }
  ]
}
```
