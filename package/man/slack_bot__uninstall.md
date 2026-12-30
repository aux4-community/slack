#### Description

Remove a single workspace installation and revoke its tokens. The app remains available for reinstallation. Confirmation is required unless you pass `--yes`. A supplied credentials file loses the revoked installation token and retains the app credentials. This does not edit the active login file. A login using a revoked token will stop working.

The command finds the private credentials file by app ID. Pass `--credentialsFile` if you used a custom path. The command uses apps.uninstall with its installation token and app credentials.

#### Usage

```console
aux4 slack bot uninstall --appId <id> [--workspace <team-id>] [--credentialsFile <path>] [--yes]
```

#### Example

```console
aux4 slack bot uninstall --appId A123 --credentialsFile "$HOME/.oauth/support.json"
```
