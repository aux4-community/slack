#### Description

Receive Slack's browser redirect through the public `GET /api/slack/oauth/callback` route. The handler stores the short-lived approval code or denial using `aux4/oauth`. It never returns a token to the browser. Configure the hosted URL and shared session store as described in the package README.

#### Usage

The API supplies the query automatically. Use `aux4 slack bot install` to finish a pending approval.
