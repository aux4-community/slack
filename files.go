package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (c *client) fileURL(raw string) error {
	u, err := url.Parse(raw)
	if err == nil && u.User == nil && u.Port() == "" && u.Scheme == "https" && (u.Host == "slack.com" || strings.HasSuffix(u.Host, ".slack.com")) {
		return nil
	}
	if strings.HasPrefix(c.api, "http://127.0.0.1:") && strings.HasPrefix(raw, strings.TrimSuffix(c.api, "/api")+"/") {
		return nil
	}
	return errors.New("Unexpected Slack file URL")
}
func (c *client) files(action string, a []string, files string) (any, error) {
	if action == "download" {
		if a[0] == "" {
			return nil, errors.New("a file ID (--fileId) is required")
		}
		if a[1] == "" {
			return nil, errors.New("an output path (--output) is required")
		}
		r, e := c.call("files.info", "file", a[0])
		if e != nil {
			return nil, e
		}
		f := sub(r, "file")
		raw := first(str(f, "url_private_download"), str(f, "url_private"))
		if e = c.fileURL(raw); e != nil {
			return nil, e
		}
		h, e := c.headers()
		if e != nil {
			return nil, e
		}
		if _, e = aux("curl", "request", raw, "--headerFile", h, "--output", a[1], "--noRedirect", "true"); e != nil {
			return nil, e
		}
		return "Saved " + a[1], nil
	}
	var e error
	channel := a[0]
	if action == "upload" {
		channel = a[2]
	}
	if channel != "" {
		channel, e = c.resolve(channel, "")
		if e != nil {
			return nil, e
		}
	}
	if action == "files" {
		return c.form("channel", channel, "count", a[1])
	}
	var paths []string
	if files != "" && json.Unmarshal([]byte(files), &paths) != nil {
		return nil, errors.New("Invalid file list")
	}
	valid := paths[:0]
	for _, path := range paths {
		if path != "" {
			valid = append(valid, path)
		}
	}
	paths = valid
	if len(paths) > 0 && a[0] != "" {
		return nil, errors.New("upload: --file and --content are mutually exclusive")
	}
	if len(paths) == 0 {
		ext := map[string]string{"markdown": "md", "md": "md", "javascript": "js", "js": "js", "typescript": "ts", "ts": "ts", "python": "py", "py": "py", "yaml": "yaml", "yml": "yaml", "shell": "sh", "bash": "sh", "ruby": "rb", "json": "json", "html": "html", "css": "css", "sql": "sql", "go": "go", "java": "java", "php": "php", "xml": "xml", "csv": "csv"}[a[1]]
		path := c.path("snippet." + first(ext, "txt"))
		data := []byte(a[0])
		if len(data) == 0 {
			if info, err := os.Stdin.Stat(); err == nil && info.Mode()&os.ModeCharDevice == 0 {
				data, e = io.ReadAll(os.Stdin)
				if e != nil {
					return nil, e
				}
			}
		}
		if len(data) == 0 {
			return nil, errors.New("upload: provide --file, --content, or piped stdin")
		}
		if e = os.WriteFile(path, data, 0600); e != nil {
			return nil, e
		}
		paths = []string{path}
	}
	uploads := []object{}
	for _, path := range paths {
		info, err := os.Stat(path)
		if err != nil || !info.Mode().IsRegular() {
			return nil, fmt.Errorf("upload: file not found: %s", path)
		}
		title := filepath.Base(path)
		if len(paths) == 1 && a[3] != "" {
			title = a[3]
		}
		r, err := c.call("files.getUploadURLExternal", "filename", info.Name(), "length", strconv.FormatInt(info.Size(), 10))
		if err != nil {
			return nil, err
		}
		raw := str(r, "upload_url")
		if err = c.fileURL(raw); err != nil {
			return nil, err
		}
		if str(r, "file_id") == "" {
			return nil, errors.New("missing upload file ID")
		}
		status, err := aux("curl", "request", raw, "--method", "POST", "--bodyFile", path, "--status", "true", "--noRedirect", "true")
		if err != nil {
			return nil, err
		}
		if code := strings.TrimSpace(string(status)); len(code) != 3 || code[0] != '2' {
			return nil, fmt.Errorf("upload failed (HTTP %s)", code)
		}
		uploads = append(uploads, object{"id": r["file_id"], "title": title})
	}
	return c.call("files.completeUploadExternal", "files", encode(uploads), "channel_id", channel, "initial_comment", a[4], "thread_ts", a[5])
}
