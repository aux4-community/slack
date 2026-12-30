#### Description

Set **your** Slack status via `users.profile.set`. Provide `--status` text and/or a `--emoji` (colon-wrapped, e.g. `:palm_tree:`), with an optional `--expiration` Unix timestamp (0 = never). Requires a **user token** — it changes your own account — so it errors clearly if only a bot token is stored.

#### Usage

```console
aux4 slack user profile set [--status <text>] [--emoji <:emoji:>] [--expiration <unix ts>]
```

--status      Status text
--emoji       Status emoji, colon-wrapped (e.g. :house:)
--expiration  Status expiration as a Unix timestamp (0 = never)

#### Example

```console
aux4 slack user profile set --status "Working remotely" --emoji ":house:"
```

```json
{
  "ok": true,
  "profile": { "status_text": "Working remotely", "status_emoji": ":house:" }
}
```
