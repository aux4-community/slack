#### Description

Search messages via `search.messages`. Requires a **user token** — `search:read` is a user-only scope — so this command always uses the stored user token and errors clearly if none is present. Use Slack's search syntax (e.g. `from:me in:#ops deploy`).

#### Usage

```console
aux4 slack search <query> [--count <n>]
```

query         Search query (required)
--count       Number of results to return (default: 20)

#### Example

```console
aux4 slack search "from:me deploy"
```

```json
{
  "ok": true,
  "messages": { "total": 1, "matches": [ { "text": "found it" } ] }
}
```
