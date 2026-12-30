# slack test suite

Run the CI-safe group with `aux4 test run --group core` from this directory. Core tests use local HTTP mocks and simulated Slack responses. Browser tests simulate provider approval without generating certificates. The `integration` group needs a real Slack login and
is skipped unless requested.

## core

- slack_auth.test.md
- slack_bot__create.test.md
- slack_bot__update.test.md
- slack_bot__install.test.md
- slack_bot__uninstall.test.md
- slack_bot__list.test.md
- slack_bot__info.test.md
- slack_bot__delete.test.md
- slack__me.test.md
- slack__search.test.md
- slack_channel.test.md
- slack_dm.test.md
- slack_message.test.md
- slack_message__react.test.md
- slack_user.test.md
- slack_user__profile.test.md
- slack_usergroup.test.md
- slack_file.test.md
- slack__injection.test.md

## integration (optional)

- slack.test.md
