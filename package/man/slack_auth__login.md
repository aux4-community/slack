#### Description

Log in as one Slack identity per file. A successful login replaces the previous local identity, including any legacy file with two tokens. Failed authentication leaves it unchanged. This does not revoke old Slack grants.

- For OAuth, choose `--as user` (default) or `--as bot`. Only the selected identity's scopes are requested and its token is saved.
- For an existing token, provide exactly one user or bot token. Slack verifies the identity via `auth.test` before saving it.

Set `SLACK_CALLBACK_URL` to the hosted HTTPS callback registered in Slack. The callback and command must share the OAuth session store.

#### Usage

```console
aux4 slack auth login [--as user|bot] [--clientId <id> --clientSecret <secret>] [--userToken <xoxp>] [--botToken <xoxb>] [--scopes <csv>] [--userScopes <csv>] [--callbackUrl <https-url>] [--tokenFile <path>]
```

--clientId       Slack app client ID (starts hosted OAuth; or SLACK_CLIENT_ID)
--clientSecret   Slack app client secret (required for OAuth; or SLACK_CLIENT_SECRET)
--userToken      Existing user token to store without a browser (or SLACK_USER_TOKEN)
--botToken       Existing bot token to store without a browser (or SLACK_BOT_TOKEN)
--scopes         Comma-separated bot scopes to request during OAuth
--userScopes     Comma-separated user scopes to request during OAuth
--callbackUrl    Hosted HTTPS callback (or SLACK_CALLBACK_URL)
--tokenFile      Where tokens are stored (default: ~/.aux4.config/.oauth/slack.json)

#### Example

```console
aux4 slack auth login --userToken xoxp-...
```

```text
Stored user token in /Users/you/.aux4.config/.oauth/slack.json
Team: Acme (T123ACME)
```
