package main

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var appID = regexp.MustCompile("^A[A-Z0-9]+$")
var botID = regexp.MustCompile("^B[A-Z0-9]+$")

type app struct {
	ID       string `json:"appId"`
	Team     string `json:"workspace"`
	Created  bool   `json:"created,omitempty"`
	Required bool   `json:"installationRequired,omitempty"`
	URL      string `json:"installUrl,omitempty"`
	Token    string `json:"botToken,omitempty"`
	Signing  string `json:"signingSecret,omitempty"`
	Bot      string `json:"botId,omitempty"`
	User     string `json:"userId,omitempty"`
}

// Keep app credentials across CLI invocations without changing the active login.
// Slack app IDs are unique, including when two workspaces use the same name.
func appDirectory() (string, error) {
	root, err := stateRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "slack-apps"), nil
}

func checkIcon(icon string) error {
	if icon == "" {
		return nil
	}
	if strings.Contains(icon, "://") {
		return https(icon, "--icon")
	}
	info, e := os.Lstat(icon)
	if e != nil || !info.Mode().IsRegular() || info.Size() < 1 || info.Size() > 10<<20 {
		return errors.New("Use an icon between 1 byte and 10 MiB.")
	}
	return nil
}
func (c *client) icon(id, icon string) error {
	if icon == "" {
		return nil
	}
	if strings.HasPrefix(icon, "https://") {
		_, e := c.call("apps.icon.set", "app_id", id, "url", icon)
		return e
	}
	h, e := c.headers()
	if e != nil {
		return e
	}
	r, e := auxJSON("curl", "request", c.api+"/apps.icon.set", "--method", "POST", "--headerFile", h, "--noRedirect", "true", "--upload", "file="+icon, "--body", encode(object{"app_id": id}))
	_, e = checked("apps.icon.set", r, e)
	return e
}
func (c *client) install(a app, creds, m object, file, redirect string, wait bool) (any, error) {
	if file == "" || redirect == "" {
		a.Required = true
		a.URL = "https://api.slack.com/apps/" + a.ID + "/oauth"
		return a, nil
	}
	var scopes []string
	for _, s := range scopesOf(m) {
		if name, ok := s.(string); ok {
			scopes = append(scopes, name)
		}
	}
	params := object{"team": a.Team, "scope": strings.Join(scopes, ",")}
	grant, e := c.authorize(file, redirect, "https://slack.com/oauth/v2/authorize", c.api+"/oauth.v2.access", params, wait)
	if e != nil || grant["installationRequired"] == true {
		return grant, e
	}
	if grant["app_id"] != a.ID || sub(grant, "team")["id"] != a.Team || first(str(grant, "token_type"), "bot") != "bot" || str(grant, "access_token") == "" {
		return nil, errors.New("Slack returned an unexpected app or workspace.")
	}
	c.token = str(grant, "access_token")
	identity, e := c.verifyBot(a.Team)
	if e != nil {
		return nil, e
	}
	creds["installationToken"] = c.token
	if e = save(file, creds, false); e != nil {
		return nil, e
	}
	fmt.Fprintln(os.Stderr, "Saved Slack installation token in", file)
	return app{ID: a.ID, Team: a.Team, Token: c.token, Signing: str(creds, "signingSecret"), Bot: str(identity, "bot_id"), User: str(identity, "user_id")}, nil
}
func (c *client) verifyBot(team string) (object, error) {
	identity, e := c.call("auth.test")
	if e != nil {
		return nil, e
	}
	if str(identity, "bot_id") == "" || identity["team_id"] != team {
		return nil, errors.New("Unexpected bot identity or workspace.")
	}
	return identity, nil
}
func (c *client) uninstall(id, team, file string, creds object) (any, error) {
	c.token = str(creds, "installationToken")
	if c.token == "" || str(creds, "clientId") == "" || str(creds, "clientSecret") == "" {
		return nil, errors.New("Use --credentialsFile from a completed OAuth installation.")
	}
	if _, e := c.verifyBot(team); e != nil {
		return nil, e
	}
	if _, e := c.call("apps.uninstall", "client_id", str(creds, "clientId"), "client_secret", str(creds, "clientSecret")); e != nil {
		return nil, e
	}
	delete(creds, "installationToken")
	return object{"appId": id, "workspace": team, "uninstalled": true}, save(file, creds, false)
}
func createLink(m object, form bool) (any, error) {
	encoded := strings.ReplaceAll(url.QueryEscape(encode(m)), "+", "%20")
	if form {
		exe, e := os.Executable()
		if e != nil {
			return nil, e
		}
		path := filepath.Join(filepath.Dir(exe), "lib", "create.html")
		if _, e = os.Stat(path); e != nil {
			path = filepath.Join(filepath.Dir(os.Args[0]), "lib", "create.html")
		}
		if _, e = os.Stat(path); e != nil {
			return nil, e
		}
		u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
		openURL(u.String() + "#" + encoded)
	}
	return object{"created": false, "createUrl": "https://api.slack.com/apps?new_app=1&manifest_json=" + encoded, "next": "Choose your workspace, create the app, then install it under OAuth & Permissions in Slack."}, nil
}
func (c *client) manage(action string, args []string) (result any, err error) {
	id, team := args[0], args[1]
	var name, scopes, endpoint, events, icon, file string
	var m, creds object
	redirect := ""
	c.token = os.Getenv("SLACK_CONFIG_TOKEN")
	wait := true
	switch action {
	case "create-bot":
		team, name, id, scopes, endpoint, events, icon, file = args[0], args[1], args[2], args[3], args[4], args[5], args[6], args[7]
		form := args[8] == "true"
		wait = args[9] == "true"
		redirect = botCallback(wait)
		if id != "" {
			if scopes+endpoint+events+icon != "" || form {
				return nil, errors.New("Use bot update to change an existing app.")
			}
			action = "install-bot"
			break
		}
		m = object{"features": object{"bot_user": object{"always_online": false}}}
		if e := configure(m, first(name, "aux4"), first(scopes, "chat:write"), endpoint, events); e != nil {
			return nil, e
		}
		if file != "" {
			if _, e := os.Lstat(file); !os.IsNotExist(e) {
				return nil, errors.New("Choose a new --credentialsFile for this app.")
			}
			if redirect != "" {
				if _, e := os.Lstat(file + ".pending"); !os.IsNotExist(e) {
					return nil, errors.New("Choose a new credentials path without a pending session.")
				}
			}
		}
		if c.token == "" || form {
			if team+file+icon != "" {
				return nil, errors.New("Set SLACK_CONFIG_TOKEN for workspace checks, credentials files or icons.")
			}
			return createLink(m, form)
		}
		if redirect != "" {
			ensure(m, "oauth_config")["redirect_urls"] = []any{redirect}
		}
	case "install-bot", "uninstall-bot":
		file = args[2]
		if action == "install-bot" {
			wait = args[3] == "true"
			redirect = botCallback(wait)
		}
	case "update-bot":
		name, scopes, endpoint, events, icon = args[2], args[3], args[4], args[5], args[6]
		if name+scopes+endpoint+events+icon == "" {
			return nil, errors.New("Supply a name, scopes, events, events URL or icon.")
		}
	}
	if e := checkIcon(icon); e != nil {
		return nil, e
	}
	if action != "create-bot" {
		if !appID.MatchString(id) {
			return nil, errors.New("Provide a Slack app ID starting with A.")
		}
		if file == "" && (action == "install-bot" || action == "uninstall-bot") {
			dir, e := appDirectory()
			if e != nil {
				return nil, e
			}
			path := filepath.Join(dir, id+".json")
			if _, e = os.Lstat(path); !os.IsNotExist(e) {
				file = path
			}
		}
		if file != "" {
			creds, err = private(file)
			if err != nil {
				return nil, err
			}
			if creds["appId"] != id || str(creds, "workspace") == "" || (team != "" && team != creds["workspace"]) {
				return nil, errors.New("Credential file does not match this app or workspace.")
			}
			team = str(creds, "workspace")
		}
	}
	if action == "uninstall-bot" {
		return c.uninstall(id, team, file, creds)
	}
	if redirect != "" && (action == "create-bot" || action == "install-bot") {
		if redirect == localCallback && !wait {
			return nil, errors.New("The localhost callback needs --wait true. Use a hosted callback for --wait false.")
		}
		if e := callback(redirect); e != nil {
			return nil, e
		}
	}
	if c.token == "" {
		return nil, errors.New("Set SLACK_CONFIG_TOKEN to a workspace configuration token.")
	}
	auth, e := c.call("auth.test")
	if e != nil {
		return nil, e
	}
	actual := str(auth, "team_id")
	if actual == "" || team != "" && team != actual {
		return nil, errors.New("Configuration token belongs to a different workspace.")
	}
	team = actual
	if action == "create-bot" {
		dir := filepath.Dir(file)
		if file == "" {
			dir, e = appDirectory()
			if e != nil {
				return nil, e
			}
			if e = os.MkdirAll(dir, 0700); e != nil {
				return nil, e
			}
			info, e := os.Lstat(dir)
			if e != nil || !info.IsDir() || info.Mode().Perm()&0077 != 0 {
				return nil, errors.New("Use an owner-only Slack app credentials directory.")
			}
		}
		probe, e := os.CreateTemp(dir, ".slack-probe-*")
		if e != nil {
			return nil, errors.New("Choose a new --credentialsFile for this app.")
		}
		probe.Close()
		os.Remove(probe.Name())
		data, e := c.call("apps.manifest.create", "manifest", encode(m))
		if e != nil {
			return nil, e
		}
		id = str(data, "app_id")
		if !appID.MatchString(id) {
			return nil, errors.New("Invalid created app ID")
		}
		defer func() {
			if err != nil {
				err = fmt.Errorf("%w. Created %s. Check the app before retrying.", err, id)
			}
		}()
		if file == "" {
			file = filepath.Join(dir, id+".json")
		}
		values := sub(data, "credentials")
		creds = object{"appId": id, "workspace": team, "clientId": values["client_id"], "clientSecret": values["client_secret"], "signingSecret": values["signing_secret"]}
		if e = save(file, creds, true); e != nil {
			return nil, e
		}
		fmt.Fprintln(os.Stderr, "Saved Slack app credentials in", file)
		if e = c.icon(id, icon); e != nil {
			return nil, e
		}
		return c.install(app{ID: id, Team: team, Created: true, Signing: str(creds, "signingSecret")}, creds, m, file, redirect, wait)
	}
	data, e := c.call("apps.manifest.export", "app_id", id)
	if e != nil {
		return nil, e
	}
	m = sub(data, "manifest")
	if str(sub(sub(m, "features"), "bot_user"), "display_name") == "" {
		return nil, errors.New("Refusing to modify an app without a bot user.")
	}
	update := func() error {
		_, err := c.call("apps.manifest.update", "app_id", id, "manifest", encode(m))
		return err
	}
	switch action {
	case "delete-bot":
		_, e = c.call("apps.manifest.delete", "app_id", id)
		return object{"appId": id, "workspace": team, "deleted": true}, e
	case "install-bot":
		if redirect != "" && file != "" {
			config := ensure(m, "oauth_config")
			urls := list(config, "redirect_urls")
			if !contains(urls, redirect) {
				config["redirect_urls"] = append(urls, redirect)
				if e = update(); e != nil {
					return nil, e
				}
			}
		}
		return c.install(app{ID: id, Team: team}, creds, m, file, redirect, wait)
	default:
		if name+scopes+events+endpoint != "" {
			if e = configure(m, name, scopes, endpoint, events); e != nil {
				return nil, e
			}
			if e = update(); e != nil {
				return nil, e
			}
		}
		if e = c.icon(id, icon); e != nil {
			return nil, e
		}
		return object{"appId": id, "workspace": team, "updated": true, "reinstallRequired": scopes+events+endpoint != ""}, nil
	}
}
