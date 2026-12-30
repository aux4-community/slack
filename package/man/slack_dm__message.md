#### Description

Routes to the shared message commands targeting a direct message. Under this entry point you normally pass `--users` (resolved to a conversation with `conversations.open`); the same commands are also reachable via `aux4 slack channel message …` with `--channel`.

#### Usage

```console
aux4 slack dm message <command> --users <ids> [options]
```

#### Example

```console
aux4 slack dm message post --users U012ABC --text "Ping!"
```
