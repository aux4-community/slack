package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

func (c *client) pages(key string) ([]object, error) {
	if rows, ok := c.cache[key]; ok {
		return rows, nil
	}
	method, params := "users.list", []string{"limit", "200"}
	if key == "channels" {
		method, params = "conversations.list", []string{"types", "public_channel,private_channel", "limit", "1000"}
	}
	rows := []object{}
	seen := map[string]bool{}
	cursor := ""
	for {
		data, e := c.call(method, append(params, "cursor", cursor)...)
		if e != nil {
			return nil, e
		}
		for _, row := range list(data, key) {
			if item, ok := row.(object); ok {
				rows = append(rows, item)
			}
		}
		cursor = str(sub(data, "response_metadata"), "next_cursor")
		if cursor == "" {
			break
		}
		if seen[cursor] {
			return nil, errors.New("Slack returned a repeated pagination cursor")
		}
		seen[cursor] = true
	}
	c.cache[key] = rows
	return rows, nil
}
func (c *client) resolve(channel, users string) (string, error) {
	if strings.HasPrefix(channel, "#") {
		rows, e := c.pages("channels")
		if e != nil {
			return "", e
		}
		for _, ch := range rows {
			if str(ch, "name") == channel[1:] {
				return str(ch, "id"), nil
			}
		}
		return "", fmt.Errorf("channel not found: %s", channel)
	}
	if channel != "" {
		return channel, nil
	}
	if users == "" {
		return "", errors.New("provide --channel <C…|#name|id> or --users <comma-separated user IDs>")
	}
	r, e := c.call("conversations.open", "users", users)
	if e != nil {
		return "", e
	}
	id := str(sub(r, "channel"), "id")
	if id == "" {
		return "", errors.New("could not open a direct message channel")
	}
	return id, nil
}
func matches(find string, fields ...string) bool {
	for _, field := range fields {
		if strings.Contains(strings.ToLower(field), strings.ToLower(find)) {
			return true
		}
	}
	return false
}
func (c *client) directory(action string, a []string) (any, error) {
	switch action {
	case "me":
		r, e := c.call("auth.test")
		if e != nil {
			return nil, e
		}
		out := object{"auth": r}
		if id := str(r, "user_id"); id != "" {
			if profile, err := c.call("users.info", "user", id); err == nil && profile["user"] != nil {
				out["user"] = profile["user"]
			}
		}
		return out, nil
	case "search":
		if a[0] == "" {
			return nil, errors.New("search: a query (--query) is required")
		}
		if c.kind != "user" {
			return nil, errors.New("search requires a user token (search:read is a user-only scope).")
		}
		return c.form("query", a[0], "count", a[1])
	case "channels":
		r, e := c.call("conversations.list", "types", a[0], "limit", a[1])
		if e != nil || a[2] == "" {
			return r, e
		}
		rows := []any{}
		for _, row := range list(r, "channels") {
			if ch, ok := row.(object); ok && matches(a[2], str(ch, "name")) {
				rows = append(rows, ch)
			}
		}
		return object{"ok": true, "query": a[2], "channels": rows}, nil
	case "channel", "join", "members":
		id, e := c.resolve(a[0], "")
		if e != nil {
			return nil, e
		}
		if action != "members" {
			return c.form("channel", id)
		}
		r, e := c.call("conversations.members", "channel", id)
		if e != nil || a[1] == "true" {
			return r, e
		}
		people, e := c.pages("members")
		if e != nil {
			return nil, e
		}
		index := map[string]object{}
		for _, p := range people {
			index[str(p, "id")] = p
		}
		rows := []object{}
		for _, key := range list(r, "members") {
			user, _ := key.(string)
			p := index[user]
			name := p["real_name"]
			if name == nil {
				name = sub(p, "profile")["real_name"]
			}
			rows = append(rows, object{"id": key, "name": p["name"], "real_name": name})
		}
		return object{"ok": true, "channel": id, "members": rows}, nil
	case "dm-open":
		if a[0] == "" {
			return nil, errors.New("one or more user IDs (--users, comma-separated) are required")
		}
		return c.form("users", a[0])
	case "dm-list":
		return c.form("types", "im,mpim", "limit", a[0])
	case "users":
		if a[1] == "" {
			return c.call("users.list", "limit", a[0])
		}
		people, e := c.pages("members")
		if e != nil {
			return nil, e
		}
		rows := []object{}
		for _, p := range people {
			profile := sub(p, "profile")
			if matches(a[1], str(p, "name"), str(p, "real_name"), str(profile, "display_name"), str(profile, "real_name")) {
				rows = append(rows, p)
			}
		}
		return object{"ok": true, "query": a[1], "members": rows}, nil
	case "user":
		if a[1] != "" {
			return c.call("users.lookupByEmail", "email", a[1])
		}
		if a[0] != "" {
			return c.call("users.info", "user", a[0])
		}
		return nil, errors.New("user: a user ID (positional) or an --email is required")
	case "profile-get":
		return c.form("user", a[0])
	case "profile-set":
		if a[0] == "" && a[1] == "" {
			return nil, errors.New("profile set: provide --status and/or --emoji")
		}
		if c.kind != "user" {
			return nil, errors.New("profile set requires a user token")
		}
		p := object{}
		if a[0] != "" {
			p["status_text"] = a[0]
		}
		if a[1] != "" {
			p["status_emoji"] = a[1]
		}
		if a[2] != "" {
			p["status_expiration"], _ = strconv.Atoi(a[2])
		}
		return c.form("profile", encode(p))
	case "usergroups":
		return c.form()
	}
	return nil, errors.New("Unknown Slack operation")
}

type bot struct {
	Name      string `json:"name"`
	App       string `json:"appId"`
	ID        string `json:"botId"`
	User      string `json:"userId"`
	Workspace string `json:"workspace,omitempty"`
}

func (c *client) bots(action string, a []string) (any, error) {
	workspace := ""
	if action == "bot-info" {
		auth, e := c.call("auth.test")
		if e != nil {
			return nil, e
		}
		workspace = str(auth, "team_id")
		if workspace == "" {
			return nil, errors.New("Missing workspace")
		}
		if a[1] != "" {
			r, e := c.call("bots.info", "bot", a[1])
			if e != nil {
				return nil, e
			}
			b := sub(r, "bot")
			if str(b, "id") != a[1] || b["deleted"] == true {
				return nil, fmt.Errorf("Active bot not found: %s", a[1])
			}
			return bot{str(b, "name"), str(b, "app_id"), a[1], str(b, "user_id"), workspace}, nil
		}
	}
	rows, e := c.pages("members")
	if e != nil {
		return nil, e
	}
	bots := []bot{}
	for _, p := range rows {
		if p["is_bot"] != true || p["deleted"] == true || str(p, "id") == "USLACKBOT" {
			continue
		}
		profile := sub(p, "profile")
		name := first(str(profile, "display_name"), str(p, "real_name"), str(profile, "real_name"), str(p, "name"))
		b := bot{name, first(str(profile, "api_app_id"), str(p, "api_app_id")), str(profile, "bot_id"), str(p, "id"), workspace}
		if b.App == "" && b.ID != "" {
			r, e := c.request("bots.info", "bot", b.ID)
			if e != nil {
				return nil, e
			}
			if r["error"] != "bot_not_found" {
				if _, e = checked("bots.info", r, nil); e != nil {
					return nil, e
				}
				b.App = str(sub(r, "bot"), "app_id")
			}
		}
		if action == "bot-info" {
			if b.App == a[0] {
				return b, nil
			}
			continue
		}
		if matches(a[0], name, b.App, b.ID, b.User, str(p, "name")) {
			bots = append(bots, b)
		}
	}
	if action == "bot-info" {
		return nil, fmt.Errorf("No active bot found for %s in %s.", a[0], workspace)
	}
	return object{"bots": bots}, nil
}
