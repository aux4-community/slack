#### Description

Routes to the shared message commands (`post`, `reply`, `read`, `replies`, `update`, `delete`, `react`) targeting this channel. Under this entry point you normally pass `--channel`; the same commands are also reachable via `aux4 slack dm message …` with `--users`.

#### Usage

```console
aux4 slack channel message <command> --channel <channel> [options]
```

#### Example

```console
aux4 slack channel message post --channel "#general" --text "Hello!"
```
