#### Description

List the workspace's user groups (subteams) via `usergroups.list`, including each group's ID, name, and handle.

#### Usage

```console
aux4 slack usergroup list [--as user|bot]
```

--as          Require the active login to match user or bot

#### Example

```console
aux4 slack usergroup list
```

```json
{
  "ok": true,
  "usergroups": [ { "id": "S123ENG", "name": "Engineering", "handle": "eng" } ]
}
```
