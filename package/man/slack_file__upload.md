#### Description

Upload content to Slack using the external-upload flow (`files.getUploadURLExternal` → PUT bytes → `files.completeUploadExternal`). Supply content three ways: one or more files via a repeatable `--file`, inline text (`--content`), or piped stdin.

- **Multiple files** — repeat `--file` to attach several files to a single message. Each file is uploaded, then one `files.completeUploadExternal` call posts them together. `--title` applies only when a single file is given; with several files each keeps its own filename as the title.
- **Snippet** — `--content` (or piped stdin) uploads one text snippet; `--filetype` (e.g. `text`, `javascript`, `python`, `sql`) sets the filename extension so Slack renders it inline. `--content` and `--file` are mutually exclusive.
- **Caption / thread** — `--comment` sets the message text (`initial_comment`) posted with the upload, and `--thread` posts it into a thread.

If `--channel` is given, the upload is shared into that channel.

#### Usage

```console
aux4 slack file upload [--file <path> ...] [--content <text>] [--filetype <type>] [--channel <channel>] [--title <title>] [--comment <text>] [--thread <ts>] [--as user|bot]
```

--file        Path to a local file; repeat to attach several to one message
--content     Inline text to upload as a snippet (mutually exclusive with --file)
--filetype    Snippet language for the filename extension (default: text)
--channel     Channel ID (C…) or #name to share the upload into
--title       Title for a single file/snippet (multiple files keep their names)
--comment     Message text posted with the upload (initial_comment)
--thread      Parent message timestamp to post the upload into a thread
--as          Require the active login to match user or bot

#### Example

```console
aux4 slack file upload --file report.csv --file chart.png --channel "#ops" --comment "nightly numbers"
```

```json
{
  "ok": true,
  "initial_comment": "nightly numbers",
  "files": [ { "id": "F_report.csv" }, { "id": "F_chart.png" } ]
}
```
