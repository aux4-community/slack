package main

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"strings"
)

var mention = regexp.MustCompile(`<[!@#][^>]*>|@[A-Za-z0-9._%+-]+(?:@[A-Za-z0-9.-]+\.[A-Za-z]{2,})?|#[A-Za-z0-9._-]+`)

func userID(rows []object, handle string) string {
	found := map[string]bool{}
	for _, p := range rows {
		id, profile := str(p, "id"), sub(p, "profile")
		if strings.EqualFold(str(p, "name"), handle) {
			return id
		}
		for _, name := range []string{str(p, "real_name"), str(profile, "real_name"), str(profile, "display_name")} {
			if strings.EqualFold(name, handle) {
				found[id] = true
			}
		}
	}
	if len(found) == 1 {
		for id := range found {
			return id
		}
	}
	return ""
}
func (c *client) compose(text, broadcast string) (string, error) {
	if broadcast != "" {
		if text != "" {
			text += " "
		}
		text += "<!" + broadcast + ">"
	}
	var err error
	result := mention.ReplaceAllStringFunc(text, func(part string) string {
		if err != nil || part[0] == '<' {
			return part
		}
		if part[0] == '#' {
			var rows []object
			rows, err = c.pages("channels")
			for _, ch := range rows {
				if str(ch, "name") == part[1:] {
					return "<#" + str(ch, "id") + ">"
				}
			}
			return part
		}
		var id string
		if strings.Contains(part[1:], "@") {
			var data object
			data, err = c.request("users.lookupByEmail", "email", part[1:])
			id = str(sub(data, "user"), "id")
		} else {
			var rows []object
			rows, err = c.pages("members")
			id = userID(rows, part[1:])
		}
		if id != "" {
			return "<@" + id + ">"
		}
		fmt.Fprintln(os.Stderr, "warning: could not resolve mention", part)
		return part
	})
	return result, err
}
func (c *client) message(action string, a []string) (any, error) {
	if action != "post" && action != "read" && a[2] == "" {
		return nil, errors.New("the message timestamp (--ts) is required")
	}
	channel, e := c.resolve(a[0], a[1])
	if e != nil {
		return nil, e
	}
	ts := a[2]
	switch action {
	case "post", "reply", "update":
		var text, thread, blocks, broadcast string
		switch action {
		case "post":
			text, thread, blocks, broadcast = a[2], a[3], a[4], a[5]
		case "reply":
			text, thread, broadcast = a[3], ts, a[4]
		case "update":
			text = a[3]
		}
		if text == "" && blocks == "" && broadcast == "" {
			return nil, errors.New("provide --text (or --blocks)")
		}
		text, e = c.compose(text, broadcast)
		if e != nil {
			return nil, e
		}
		if action == "update" {
			return c.form("channel", channel, "ts", ts, "text", text)
		}
		return c.form("channel", channel, "text", text, "thread_ts", thread, "blocks", blocks)
	case "read":
		return c.form("channel", channel, "limit", a[2])
	case "replies":
		return c.form("channel", channel, "ts", ts)
	case "delete":
		return c.form("channel", channel, "ts", ts)
	case "react-list":
		return c.form("channel", channel, "timestamp", ts, "full", "true")
	default:
		if a[3] == "" {
			return nil, errors.New("an emoji name (--emoji) is required")
		}
		return c.form("channel", channel, "timestamp", ts, "name", a[3])
	}
}
