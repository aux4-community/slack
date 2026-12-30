#### Description

The `slack` command group is a Slack Web API client. Work is organized into target-scoped groups: `auth`, `bot`, `channel`, `dm`, `user`, `usergroup`, and `file`, plus the flat `me` and `search` commands.

Message operations (post, reply, read, replies, update, delete, react) are defined once under a shared `message` group and reached from both `slack channel message …` and `slack dm message …`. Each message command targets a conversation with `--channel` or `--users`.

Bot provisioning uses Slack app manifests. Each directory and messaging request is signed with a stored user token (`xoxp-…`, acts as you) or bot token (`xoxb-…`, acts as your app); use `--as` to require a matching login.

#### Usage

```console
aux4 slack <group> <command> [options]
```

#### Example

```console
aux4 slack auth login --clientId ID --clientSecret SECRET
aux4 slack channel message post --channel "#general" --text "Hello!"
```
