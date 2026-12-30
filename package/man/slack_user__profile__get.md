#### Description

Get a user's profile via `users.profile.get`. With no `--user`, returns your own profile.

#### Usage

```console
aux4 slack user profile get [--user <id>] [--as user|bot]
```

--user        User ID to fetch (defaults to you)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack user profile get
```

```json
{
  "ok": true,
  "profile": { "real_name": "Sally Ride", "display_name": "sallyr" }
}
```
