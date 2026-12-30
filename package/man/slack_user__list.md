#### Description

List workspace users via `users.list`. Pass `--find <query>` to filter client-side by a substring of `name`, real name, or display name.

#### Usage

```console
aux4 slack user list [--limit <n>] [--find <query>] [--as user|bot]
```

--limit       Number of users to return (default: 100)
--find        Filter users by name/real name/display name substring
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack user list --find sally
```

```json
{
  "ok": true,
  "query": "sally",
  "members": [ { "id": "U0USER", "name": "sally" } ]
}
```
