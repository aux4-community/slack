#### Description

Routes to the reaction commands (`add`, `list`, `remove`) for a message. Target with `--channel` or `--users`.

#### Usage

```console
aux4 slack channel message react <command> --channel <channel> --ts <ts> [options]
```

#### Example

```console
aux4 slack channel message react add --channel "#ops" --ts 1700000001.000100 --emoji thumbsup
```
