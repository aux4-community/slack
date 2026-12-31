#### Description

Use a Slack preset webhook on a command VM with asynchronous delivery and the envelope payload format. The gateway answers the Slack challenge. The command verifies the signature and timestamp again. It accepts only ordinary DMs matching the configured workspace, app, sender and conversation. The agent receives the text on stdin. Its reply goes to the same DM.

#### Usage

Bind the webhook to `slack bot event`. Set `SLACK_TEAM_ID`, `SLACK_APP_ID`, `SLACK_DM_USER`, `SLACK_DM_CHANNEL`, `SLACK_AGENT` and `SLACK_CONVERSATION` on the VM. Store `SLACK_SIGNING_SECRET` and `SLACK_BOT_TOKEN` as secrets. Install `aux4/cloud` and grant the VM access to the agent's exact `ask/<conversation>` command. Subscribe to `message.im` with `im:history` and grant `chat:write` for replies.
