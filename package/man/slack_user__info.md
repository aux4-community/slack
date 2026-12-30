#### Description

Show information about a user. Pass the positional user ID (`users.info`) or `--email <addr>` (`users.lookupByEmail`). One of the two is required.

#### Usage

```console
aux4 slack user info [<userId>] [--email <addr>] [--as user|bot]
```

userId        User ID, e.g. U012ABC (required unless --email is given)
--email       Look up a user by email address instead of ID
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack user info --email sally@acme.com
```

```json
{
  "ok": true,
  "user": { "id": "U0USER", "name": "sally", "real_name": "Sally Ride" }
}
```
