// The Slack adapter handles provider-specific validation and transformations.
// HTTP, authorization and hosted session storage belong to aux4 commands.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type object = map[string]any

func str(o object, k string) string { v, _ := o[k].(string); return v }
func sub(o object, k string) object { v, _ := o[k].(object); return v }
func list(o object, k string) []any { v, _ := o[k].([]any); return v }
func first(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
func parse(data []byte) (object, error) {
	var o object
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if d.Decode(&o) != nil || o == nil || d.Decode(new(any)) != io.EOF {
		return nil, errors.New("invalid JSON response")
	}
	return o, nil
}
func read(file string) (object, error) {
	b, e := os.ReadFile(file)
	if e != nil {
		return nil, e
	}
	return parse(b)
}
func private(file string) (object, error) {
	info, e := os.Lstat(file)
	if e != nil || !info.Mode().IsRegular() || (info.Mode().Perm() != 0600 && info.Mode().Perm() != 0400) {
		return nil, errors.New("Use a private credentials file with permissions 0600.")
	}
	return read(file)
}
func save(file string, v any, exclusive bool) error {
	dir := filepath.Dir(file)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".slack-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	e = json.NewEncoder(f).Encode(v)
	closeErr := f.Close()
	if e != nil {
		return e
	}
	if closeErr != nil {
		return closeErr
	}
	if exclusive {
		return os.Link(f.Name(), file)
	}
	return os.Rename(f.Name(), file)
}

type client struct {
	work, api, token, kind string
	cache                  map[string][]object
}

func (c *client) path(name string) string { return filepath.Join(c.work, name) }
func command(name string, args ...string) *exec.Cmd {
	return commandContext(context.Background(), name, args...)
}
func commandContext(ctx context.Context, name string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, name, args...)
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		switch key {
		case "SLACK_SIGNING_SECRET", "SLACK_CONFIG_TOKEN", "SLACK_USER_TOKEN", "SLACK_BOT_TOKEN", "SLACK_CLIENT_SECRET":
			continue
		}
		cmd.Env = append(cmd.Env, entry)
	}
	return cmd
}
func aux(args ...string) ([]byte, error) {
	cmd := command("aux4", args...)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("aux4 %s %s failed", args[0], args[1])
	}
	return data, nil
}
func auxJSON(args ...string) (object, error) {
	b, e := aux(args...)
	if e != nil {
		return nil, e
	}
	return parse(b)
}

// Send credentials only into the private pipe to aux4 curl. Never print
// an intermediate request to the terminal or redirect it to a regular file.
func (c *client) form(pairs ...string) (object, error) {
	info, e := os.Stdout.Stat()
	if e != nil || info.Mode()&os.ModeNamedPipe == 0 {
		return nil, errors.New("Slack form output requires a pipe to aux4 curl")
	}
	return c.payload(pairs...), nil
}
func (c *client) payload(pairs ...string) object {
	form := map[string]string{}
	for i := 0; i < len(pairs); i += 2 {
		if pairs[i+1] != "" {
			form[pairs[i]] = pairs[i+1]
		}
	}
	return object{"headers": object{"Authorization": "Bearer " + c.token}, "form": form}
}
func (c *client) headers() (string, error) {
	path := c.path("headers")
	if c.token == "" || strings.ContainsAny(c.token, "\r\n") {
		return "", errors.New("Invalid Slack token")
	}
	return path, save(path, object{"Authorization": "Bearer " + c.token}, false)
}
func checked(method string, r object, e error) (object, error) {
	if e != nil {
		return nil, e
	}
	if r["ok"] != true {
		return nil, fmt.Errorf("%s failed: %s", method, first(str(r, "error"), "unknown_error"))
	}
	return r, nil
}
func (c *client) request(method string, pairs ...string) (object, error) {
	cmd := command("aux4", "curl", "form", c.api+"/"+method)
	cmd.Stdin = strings.NewReader(encode(c.payload(pairs...)))
	cmd.Stderr = os.Stderr
	data, e := cmd.Output()
	if e != nil {
		return nil, fmt.Errorf("%s request failed", method)
	}
	return parse(data)
}
func (c *client) call(method string, pairs ...string) (object, error) {
	r, e := c.request(method, pairs...)
	return checked(method, r, e)
}
func (c *client) load(file, as string) (object, error) {
	login, e := read(file)
	if e != nil {
		return nil, errors.New("No Slack token stored. Use aux4 slack auth login.")
	}
	bot, user := str(login, "botToken"), str(login, "userToken")
	switch {
	case bot != "" && user != "":
		return nil, errors.New("This file contains both Slack identities. Log in again.")
	case bot != "":
		c.kind, c.token = "bot", bot
	case user != "":
		c.kind, c.token = "user", user
	default:
		return nil, errors.New("No Slack token stored.")
	}
	if as != "" && as != c.kind {
		return nil, fmt.Errorf("Logged in as %s. Log in as %s first.", c.kind, as)
	}
	return login, nil
}
func (c *client) run(action string, a []string) (any, error) {
	switch action {
	case "event":
		return c.event()
	case "check":
		b, e := io.ReadAll(os.Stdin)
		if e != nil {
			return nil, e
		}
		if len(b) == 0 {
			return nil, errors.New("Slack request failed")
		}
		data, e := parse(b)
		return checked(a[0], data, e)
	case "login", "logout", "status":
		return c.auth(action, a)
	case "create-bot", "install-bot", "update-bot", "uninstall-bot", "delete-bot":
		return c.manage(action, a)
	}
	var files string
	if action == "upload" {
		files = a[len(a)-1]
		a = a[:len(a)-1]
	}
	n := len(a)
	if n < 3 {
		return nil, errors.New("Use aux4 slack --help")
	}
	file := a[n-2]
	c.api = a[n-1]
	a = a[:n-2]
	as := ""
	if action != "search" && action != "profile-set" {
		as = a[len(a)-1]
		a = a[:len(a)-1]
	}
	if action == "bot-info" {
		if (a[0] == "") == (a[1] == "") {
			return nil, errors.New("Provide exactly one of --appId or --botId.")
		}
		if a[0] != "" && !appID.MatchString(a[0]) {
			return nil, errors.New("Use an app ID starting with A.")
		}
		if a[1] != "" && !botID.MatchString(a[1]) {
			return nil, errors.New("Use a bot ID starting with B.")
		}
	}
	if _, e := c.load(file, as); e != nil {
		return nil, e
	}
	switch action {
	case "files", "download", "upload":
		return c.files(action, a, files)
	case "bot-info", "list-bots":
		return c.bots(action, a)
	case "post", "reply", "read", "replies", "delete", "update", "react-add", "react-list", "react-remove":
		return c.message(action, a)
	default:
		return c.directory(action, a)
	}
}
func run() error {
	if len(os.Args) < 3 {
		return errors.New("Use aux4 slack --help")
	}
	work, e := os.MkdirTemp("", "aux4-slack-*")
	if e != nil {
		return e
	}
	defer os.RemoveAll(work)
	c := client{work: work, api: "https://slack.com/api", cache: map[string][]object{}}
	v, e := c.run(os.Args[1], os.Args[2:])
	if e != nil {
		return e
	}
	if v == nil {
		return nil
	}
	if s, ok := v.(string); ok {
		fmt.Println(s)
		return nil
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(v)
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
