# slack file

Part of the `core` group. Exercises the modern Slack external-upload flow
against an `aux4/mock` server: `files.getUploadURLExternal` reserves an upload
URL (pointed back at the same mock), the CLI POSTs the raw file bytes to it, and
`files.completeUploadExternal` attaches every uploaded file to one message. The
byte upload carries no `Content-Type` header, so it relies on the mock's
catch-all body parser to record the raw bytes — proven here with
`aux4 mock verify --body-contains`. The download case stubs `files.info` with a
private download URL that also points back at the mock.

```beforeAll
aux4 aux4 pkger install aux4/mock >/dev/null 2>&1 || true
```

```afterAll
aux4 mock stop --port 19319 2>/dev/null
pkill -f "19319" 2>/dev/null
rm -f downloaded.csv
```

```file:slack-token.json
{
  "team": {
    "id": "T123ACME",
    "name": "Acme"
  },
  "userToken": "xoxp-test-user",
  "scopes": {
    "user": []
  }
}
```

```file:notes.txt
slack upload payload
```

```file:report.csv
a,b,c
1,2,3
```

## upload

### should upload a single file and share it into a channel

```timeout
30000
```

```execute
aux4 mock start --port 19319 >/dev/null 2>&1
sleep 1
aux4 mock stub --port 19319 --method POST --path /conversations.list --status 200 --body '{"ok":true,"channels":[{"id":"C123GENERAL","name":"general","is_channel":true}],"response_metadata":{"next_cursor":""}}'
aux4 mock stub --port 19319 --method POST --path /files.getUploadURLExternal --status 200 --body '{"ok":true,"upload_url":"http://127.0.0.1:19319/api/upload-xyz","file_id":"F_${body.filename}"}'
aux4 mock stub --port 19319 --method POST --path /upload-xyz --status 200 --body 'OK'
aux4 mock stub --port 19319 --method POST --path /files.completeUploadExternal --status 200 --body '{"ok":true,"files":${body.files},"channel_id":"${body.channel_id}","initial_comment":"${body.initial_comment}","thread_ts":"${body.thread_ts}"}'
aux4 mock stub --port 19319 --method POST --path /files.list --status 200 --body '{"ok":true,"files":[{"id":"F123UPLOAD","name":"notes.txt","title":"notes"}]}'
aux4 mock stub --port 19319 --method POST --path /files.info --status 200 --body '{"ok":true,"file":{"id":"F123UPLOAD","name":"notes.txt","url_private_download":"http://127.0.0.1:19319/api/files-download"}}'
aux4 mock stub --port 19319 --method GET --path /files-download --status 200 --contentType text/csv --body 'slack,mock,file'
aux4 slack file upload --file notes.txt --channel "#general" --title "Notes" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
```

```expect:partial
"channel_id": "C123GENERAL"
```

### should record the raw file bytes at the external upload URL

The byte upload sends the file contents with no `Content-Type` header; the mock
records it via its catch-all body parser, so `--body-contains` matches the raw
bytes of `notes.txt`.

```timeout
30000
```

```execute
aux4 mock verify --port 19319 --method POST --path /upload-xyz --body-contains "slack upload payload"
```

```expect:partial
verify ok
```

### should attach multiple files to one message with a comment

```timeout
30000
```

```execute
aux4 slack file upload --file notes.txt --file report.csv --channel "#general" --comment "two files" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
```

```expect:partial
"initial_comment": "two files"
```

```expect:partial
"id": "F_notes.txt"
```

```expect:partial
"id": "F_report.csv"
```

### should upload inline content as a snippet and record the bytes

```timeout
30000
```

```execute
aux4 slack file upload --content "console.log(42)" --filetype javascript --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api >/dev/null
aux4 mock verify --port 19319 --method POST --path /upload-xyz --body-contains "console.log(42)"
```

```expect:partial
verify ok
```

### should read piped stdin as the snippet body and record the bytes

```timeout
30000
```

```execute
echo "piped snippet body" | aux4 slack file upload --filetype text --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api >/dev/null
aux4 mock verify --port 19319 --method POST --path /upload-xyz --body-contains "piped snippet body"
```

```expect:partial
verify ok
```

### should reject --file and --content together

```timeout
30000
```

```execute
aux4 slack file upload --file notes.txt --content "oops" --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
```

```error:partial
--file and --content are mutually exclusive
```

## list

### should list files

```timeout
30000
```

```execute
aux4 slack file list --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
```

```expect:partial
"name": "notes.txt"
```

## download

### should save the file contents to the output path

```timeout
30000
```

```execute
aux4 slack file download F123UPLOAD --output downloaded.csv --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
cat downloaded.csv
```

```expect:partial
slack,mock,file
```

### should require an output path

```timeout
30000
```

```execute
aux4 slack file download F123UPLOAD --tokenFile slack-token.json --apiUrl http://127.0.0.1:19319/api
```

```error:partial
an output path (--output) is required
```
