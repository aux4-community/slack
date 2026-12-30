#### Description

Remove the stored Slack token file, deleting the local login. If no token file exists, it reports that there is nothing to remove.

#### Usage

```console
aux4 slack auth logout [--tokenFile <path>]
```

--tokenFile   Where tokens are stored (default: ~/.aux4.config/.oauth/slack.json)

#### Example

```console
aux4 slack auth logout
```

```text
Removed /Users/you/.aux4.config/.oauth/slack.json
```
