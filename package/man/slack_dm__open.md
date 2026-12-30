#### Description

Open (or fetch) a direct message conversation with one or more users via `conversations.open` and print the conversation. Use the returned conversation ID as a `--channel` value, or just pass `--users` directly to the message commands.

#### Usage

```console
aux4 slack dm open --users <ids> [--as user|bot]
```

--users       Comma-separated user IDs, e.g. U012ABC,U345DEF (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack dm open --users U012ABC
```

```json
{
  "ok": true,
  "channel": { "id": "D123DM" }
}
```
