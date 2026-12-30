#### Description

Show the current authentication state: the team, the active identity and its `auth.test` result. Tokens are masked (e.g. `xoxb-…abcd`) and never printed in full.

#### Usage

```console
aux4 slack auth status [--tokenFile <path>]
```

--tokenFile   Where tokens are stored (default: ~/.aux4.config/.oauth/slack.json)

#### Example

```console
aux4 slack auth status
```

```text
Team: Acme (T123ACME)
user: xoxp-…abcd  ok as sally (U0USER)
```
