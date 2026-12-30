package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestManifestMerge(t *testing.T) {
	m := object{"display_information": object{"description": "keep"}, "oauth_config": object{"scopes": object{"user": []any{"search:read"}}}, "settings": object{"event_subscriptions": object{"user_events": []any{"app_home_opened"}}}}
	if err := configure(m, "Support", "im:history, chat:write,im:history", "https://example.org/events", "message.im"); err != nil {
		t.Fatal(err)
	}
	if len(scopesOf(m)) != 2 || str(sub(m, "display_information"), "description") != "keep" || !contains(list(sub(sub(m, "oauth_config"), "scopes"), "user"), "search:read") {
		t.Fatal("manifest lost existing fields or duplicated scopes")
	}
	if err := configure(m, "", "", "", "none"); err != nil {
		t.Fatal(err)
	}
	subsc := sub(sub(m, "settings"), "event_subscriptions")
	if subsc["bot_events"] != nil || !contains(list(subsc, "user_events"), "app_home_opened") {
		t.Fatal("unexpected removal of user subscriptions")
	}
}
func TestPrivateCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "client")
	if err := save(path, object{"clientId": "first"}, true); err != nil {
		t.Fatal(err)
	}
	if err := save(path, object{"clientId": "second"}, true); err == nil {
		t.Fatal("overwrote credentials")
	}
	data, e := private(path)
	if e != nil || str(data, "clientId") != "first" {
		t.Fatal("unexpected credentials")
	}
	if err := os.Chmod(path, 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := private(path); err == nil {
		t.Fatal("accepted public credentials")
	}
}
func TestMentions(t *testing.T) {
	c := client{cache: map[string][]object{"members": {{"id": "U1", "name": "dev", "real_name": "Alex"}, {"id": "U2", "name": "ops", "real_name": "Alex"}}, "channels": {{"name": "general", "id": "C1"}}}}
	text, e := c.compose("@Alex @dev #general <@U1> <!here>\n", "")
	if e != nil || text != "@Alex <@U1> <#C1> <@U1> <!here>\n" {
		t.Fatal("ambiguous mention or markup was rewritten")
	}
}
func TestFileHosts(t *testing.T) {
	c := client{api: "https://slack.com/api"}
	for _, raw := range []string{"https://files.slack.com.evil.example/path", "https://slack.com@evil.example/path", "http://files.slack.com/path", "https://evil.example@files.slack.com/path"} {
		if c.fileURL(raw) == nil {
			t.Errorf("accepted %s", raw)
		}
	}
	if c.fileURL("https://files.slack.com/path") != nil {
		t.Fatal("refused Slack file")
	}
}
func TestCommandEnvironment(t *testing.T) {
	for _, key := range []string{"SLACK_CLIENT_SECRET", "SLACK_CONFIG_TOKEN", "SLACK_USER_TOKEN", "SLACK_BOT_TOKEN"} {
		t.Setenv(key, "sensitive-value")
	}
	if strings.Contains(strings.Join(command("aux4", "curl", "form").Env, "\n"), "sensitive-value") {
		t.Fatal("unrelated Slack credentials inherited")
	}
}

func TestBotCallback(t *testing.T) {
	for _, key := range []string{"SLACK_CALLBACK_URL", "CLOUD_SYNC_URL", "CLOUD_STATE_DIR"} {
		t.Setenv(key, "")
	}
	if botCallback(true) != "http://localhost:9876/callback" || botCallback(false) != "" {
		t.Fatal("unexpected local callback")
	}
	t.Setenv("CLOUD_SYNC_URL", "https://cloud.example/sync")
	if botCallback(true) != "" {
		t.Fatal("Cloud cannot receive a desktop redirect")
	}
	t.Setenv("SLACK_CALLBACK_URL", "https://host.example/api/slack/oauth/callback")
	if botCallback(true) != os.Getenv("SLACK_CALLBACK_URL") || botCallback(false) != os.Getenv("SLACK_CALLBACK_URL") {
		t.Fatal("hosted callback was overridden")
	}
}
