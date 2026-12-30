#### Description

Download a file's contents to a local path. Looks up the file with `files.info`, then fetches its private download URL with the stored bearer token and writes the bytes to `--output`.

#### Usage

```console
aux4 slack file download <fileId> --output <path> [--as user|bot]
```

fileId        File ID, e.g. F123ABC (required)
--output      Output file path (required)
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack file download F123UPLOAD --output ./report.csv
```

```text
Saved ./report.csv
```
