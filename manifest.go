package main

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

func ensure(parent object, key string) object {
	child := sub(parent, key)
	if child == nil {
		child = object{}
		parent[key] = child
	}
	return child
}

var identifier = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9_.:-]*$")

func csv(raw, label string) ([]any, error) {
	var out []any
	seen := map[string]bool{}
	for _, v := range strings.Split(raw, ",") {
		v = strings.TrimSpace(v)
		if !identifier.MatchString(v) {
			return nil, fmt.Errorf("Invalid %s list.", label)
		}
		if !seen[v] {
			out = append(out, v)
			seen[v] = true
		}
	}
	return out, nil
}
func contains(items []any, value string) bool {
	for _, v := range items {
		if v == value {
			return true
		}
	}
	return false
}
func scopesOf(m object) []any { return list(sub(sub(m, "oauth_config"), "scopes"), "bot") }
func writable(features object) {
	home := ensure(features, "app_home")
	home["messages_tab_enabled"] = true
	home["messages_tab_read_only_enabled"] = false
}
func configure(m object, name, scopes, endpoint, events string) error {
	if endpoint != "" {
		if e := https(endpoint, "--eventsUrl"); e != nil {
			return e
		}
	}
	features := ensure(m, "features")
	if name != "" {
		if strings.TrimSpace(name) == "" || utf8.RuneCountInString(name) > 35 {
			return errors.New("Use a bot name of 1 to 35 characters.")
		}
		ensure(m, "display_information")["name"] = name
		ensure(features, "bot_user")["display_name"] = name
	}
	if scopes != "" {
		items, e := csv(scopes, "--scopes")
		if e != nil {
			return e
		}
		ensure(ensure(m, "oauth_config"), "scopes")["bot"] = items
		if features["app_home"] == nil && contains(items, "im:history") {
			writable(features)
		}
	}
	settings := sub(m, "settings")
	subscriptions := sub(settings, "event_subscriptions")
	if events == "none" {
		if endpoint != "" {
			return errors.New("Do not combine --events none with --eventsUrl.")
		}
		if len(list(subscriptions, "user_events")) > 0 {
			delete(subscriptions, "bot_events")
		} else {
			delete(settings, "event_subscriptions")
		}
		return nil
	}
	if events != "" || endpoint != "" {
		settings = ensure(m, "settings")
		subscriptions = ensure(settings, "event_subscriptions")
		if endpoint != "" {
			subscriptions["request_url"] = endpoint
		}
		if events != "" {
			items, e := csv(events, "--events")
			if e != nil {
				return e
			}
			subscriptions["bot_events"] = items
			if contains(items, "message.im") {
				writable(features)
			}
		}
		if str(subscriptions, "request_url") == "" && settings["socket_mode_enabled"] != true {
			return errors.New("Provide --eventsUrl for bot events.")
		}
		if len(list(subscriptions, "bot_events")) == 0 {
			return errors.New("Provide --events with your first --eventsUrl.")
		}
	}
	required := map[string]string{"app_mention": "app_mentions:read", "message.im": "im:history", "message.channels": "channels:history", "message.mpim": "mpim:history", "message.groups": "groups:history"}
	for _, v := range list(subscriptions, "bot_events") {
		event, _ := v.(string)
		if scope := required[event]; scope != "" && !contains(scopesOf(m), scope) {
			return fmt.Errorf("%s requires %s in --scopes.", event, scope)
		}
	}
	return nil
}
