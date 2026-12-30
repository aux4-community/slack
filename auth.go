package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

func openURL(raw string) {
	switch runtime.GOOS {
	case "darwin":
		_ = command("open", raw).Run()
	case "windows":
		_ = command("rundll32", "url.dll,FileProtocolHandler", raw).Run()
	default:
		_ = command("xdg-open", raw).Run()
	}
}
func https(raw, field string) error {
	u, e := url.Parse(raw)
	if e != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(raw, "# \n\r\t") {
		return fmt.Errorf("%s requires an HTTPS URL without credentials or a fragment.", field)
	}
	return nil
}

const localCallback = "http://localhost:9876/callback"

func botCallback(wait bool) string {
	if raw := os.Getenv("SLACK_CALLBACK_URL"); raw != "" {
		return raw
	}
	// A browser on another machine cannot reach this process via localhost.
	if !wait || os.Getenv("CLOUD_SYNC_URL") != "" || os.Getenv("CLOUD_STATE_DIR") != "" {
		return ""
	}
	return localCallback
}

func callback(raw string) error {
	if raw == localCallback {
		return nil
	}
	if https(raw, "SLACK_CALLBACK_URL") != nil || strings.Contains(raw, "?") {
		return errors.New("Set SLACK_CALLBACK_URL to a hosted HTTPS callback.")
	}
	u, _ := url.Parse(raw)
	switch strings.ToLower(u.Hostname()) {
	case "localhost", "127.0.0.1", "::1":
		return errors.New("Use a hosted HTTPS callback without query parameters.")
	}
	return nil
}

var statePattern = regexp.MustCompile("^[0-9a-f]{64}$")

func stateRoot() (string, error) {
	if root := os.Getenv("CLOUD_STATE_DIR"); root != "" {
		return root, nil
	}
	home, e := os.UserHomeDir()
	if e != nil {
		return "", e
	}
	return filepath.Join(home, ".oauth"), nil
}

func localApproval(state string) (object, error) {
	if !statePattern.MatchString(state) {
		return nil, errors.New("Invalid Slack OAuth state.")
	}
	root, e := stateRoot()
	if e != nil {
		return nil, e
	}
	return auxJSON("oauth", "session", "poll", "--id", "slack_"+state, "--dir", filepath.Join(root, "slack-sessions"))
}

func (c *client) authorize(file, redirect, authURL, tokenURL string, params object, wait bool) (object, error) {
	if e := callback(redirect); e != nil {
		return nil, e
	}
	pending := file + ".pending"
	creds, e := private(file)
	if e != nil {
		return nil, e
	}
	var p object
	if _, err := os.Lstat(pending); err == nil {
		p, e = private(pending)
		if e != nil {
			return nil, e
		}
		if p["clientId"] != creds["clientId"] || str(p, "tokenUrl") != tokenURL || !statePattern.MatchString(str(p, "state")) {
			return nil, errors.New("Invalid pending authorization file.")
		}
		if expired(p) {
			if e = os.Remove(pending); e != nil {
				return nil, e
			}
			p = nil
		}
	}
	if p == nil {
		_, e = aux("oauth", "begin", "--credentialsFile", file, "--sessionFile", pending, "--authUrl", authURL, "--tokenUrl", tokenURL, "--redirectUri", redirect, "--params", encode(params), "--pkce", "false")
		if e != nil {
			return nil, e
		}
		p, e = private(pending)
		if e != nil {
			return nil, e
		}
		if wait && redirect != localCallback {
			openURL(str(p, "url"))
		}
	} else if p["redirectUri"] != redirect || encode(params) != encode(p["params"]) {
		return nil, errors.New("Pending OAuth request differs. Wait for it to expire before retrying.")
	}
	state := str(p, "state")
	if !statePattern.MatchString(state) {
		return nil, errors.New("Invalid Slack OAuth state.")
	}
	if redirect == localCallback {
		return auxJSON("oauth", "complete", "--credentialsFile", file, "--sessionFile", pending, "--tokenUrl", tokenURL)
	}
	if wait {
		fmt.Fprintln(os.Stderr, "Approve the installation in Slack:\n"+str(p, "url"))
	}
	for !expired(p) {
		response, err := localApproval(state)
		if err != nil {
			return nil, err
		}
		switch response["status"] {
		case "ready":
			approval := c.path("approval")
			if err = save(approval, object{"state": state, "code": response["code"]}, true); err != nil {
				return nil, err
			}
			return auxJSON("oauth", "complete", "--credentialsFile", file, "--sessionFile", pending, "--responseFile", approval, "--tokenUrl", tokenURL)
		case "pending":
			if !wait {
				return object{"installationRequired": true, "authorizeUrl": p["url"], "appId": creds["appId"], "workspace": creds["workspace"]}, nil
			}
			time.Sleep(2 * time.Second)
			continue
		}
		break
	}
	_ = os.Remove(pending)
	return nil, errors.New("Slack authorization declined or expired. Restart bot install.")
}
func expired(p object) bool {
	n, _ := p["expires"].(json.Number)
	ts, _ := n.Int64()
	return ts <= time.Now().Unix()
}
func teamLabel(data object) string {
	team := sub(data, "team")
	if team == nil {
		return ""
	}
	return fmt.Sprintf("Team: %s (%s)", first(str(team, "name"), "?"), first(str(team, "id"), "?"))
}
func (c *client) auth(action string, a []string) (any, error) {
	switch action {
	case "logout":
		err := os.Remove(a[0])
		if os.IsNotExist(err) {
			return "No stored Slack credentials to remove.", nil
		}
		if err != nil {
			return nil, err
		}
		return "Removed " + a[0], nil
	case "status":
		if _, e := os.Stat(a[0]); os.IsNotExist(e) {
			return "Not logged in. Use aux4 slack auth login.", nil
		}
		data, e := c.load(a[0], "")
		if e != nil {
			return nil, e
		}
		c.api = a[1]
		status := "auth.test failed"
		if info, err := c.call("auth.test"); err == nil {
			status = fmt.Sprintf("ok as %s (%s)", first(str(info, "user"), "?"), first(str(info, "user_id"), str(info, "bot_id"), "?"))
		}
		mask := "…"
		if len(c.token) > 9 {
			mask = c.token[:5] + "…" + c.token[len(c.token)-4:]
		}
		return strings.TrimSpace(fmt.Sprintf("%s\n%s: %s  %s", teamLabel(data), c.kind, mask, status)), nil
	}
	user, bot := first(a[0], os.Getenv("SLACK_USER_TOKEN")), first(a[1], os.Getenv("SLACK_BOT_TOKEN"))
	secret := first(a[3], os.Getenv("SLACK_CLIENT_SECRET"))
	file, kind := a[9], a[11]
	c.api = a[10]
	if user != "" && bot != "" {
		return nil, errors.New("login: provide only one Slack token.")
	}
	data := object{}
	if user != "" || bot != "" {
		pasted := "user"
		if bot != "" {
			pasted = "bot"
		}
		kind = first(kind, pasted)
		if kind != pasted {
			return nil, errors.New("login: the token must match --as user or --as bot.")
		}
		c.token = first(bot, user)
		auth, e := c.call("auth.test")
		if e != nil {
			return nil, e
		}
		if (str(auth, "bot_id") != "") != (kind == "bot") {
			return nil, errors.New("login: Slack returned a different identity type.")
		}
		data[kind+"Token"] = c.token
		data["team"] = object{"id": auth["team_id"], "name": auth["team"]}
		if kind == "bot" {
			data["botUserId"] = auth["user_id"]
		} else {
			data["userId"] = auth["user_id"]
		}
	} else if a[2] != "" && secret != "" {
		kind = first(kind, "user")
		path := c.path("client")
		if e := save(path, object{"clientId": a[2], "clientSecret": secret}, true); e != nil {
			return nil, e
		}
		params := object{"user_scope": a[5]}
		if kind == "bot" {
			params = object{"scope": a[4]}
		}
		grant, e := c.authorize(path, a[6], a[7], a[8], params, true)
		if e != nil {
			return nil, e
		}
		identity := grant
		if kind == "user" {
			identity = sub(grant, "authed_user")
			data["userId"] = identity["id"]
		} else {
			data["botUserId"] = grant["bot_user_id"]
		}
		if str(identity, "access_token") == "" || first(str(identity, "token_type"), kind) != kind {
			return nil, errors.New("Unexpected OAuth identity")
		}
		data[kind+"Token"] = identity["access_token"]
		data["team"] = grant["team"]
		data["scopes"] = object{kind: strings.Split(str(identity, "scope"), ",")}
	} else {
		return nil, errors.New("login: provide --clientId and --clientSecret for OAuth, or --userToken/--botToken to store one token")
	}
	if e := save(file, data, false); e != nil {
		return nil, e
	}
	return strings.TrimSpace(fmt.Sprintf("Stored %s token in %s\n%s", kind, file, teamLabel(data))), nil
}
