#### Description

Show your Slack identity for the selected token (calls `auth.test` and, when available, `users.info`). Use `--as bot` to see the app's identity.

#### Usage

```console
aux4 slack me [--as user|bot]
```

--as          Require the active login to match user or bot

#### Example

```console
aux4 slack me
```

```json
{
  "auth": { "ok": true, "user": "sally", "user_id": "U0USER" },
  "user": { "id": "U0USER", "name": "sally", "real_name": "Sally Ride" }
}
```
