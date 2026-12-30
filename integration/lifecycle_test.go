package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"testing"
)

// Only operate on an app created in this run, using a new credentials path.
func TestBotLifecycle(t *testing.T) {
	if os.Getenv("SLACK_TEST_LIVE") != "yes" {
		t.Skip("live Slack test disabled")
	}
	team := os.Getenv("SLACK_TEST_WORKSPACE")
	if !regexp.MustCompile("^T[A-Z0-9]+$").MatchString(team) || os.Getenv("SLACK_CONFIG_TOKEN") == "" || os.Getenv("SLACK_CALLBACK_URL") == "" {
		t.Fatal("Set SLACK_TEST_WORKSPACE, SLACK_CONFIG_TOKEN and SLACK_CALLBACK_URL for a sandbox workspace")
	}
	dir, err := os.MkdirTemp("", "aux4-test-")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, "app.json")
	login := filepath.Join(dir, "login.json")
	t.Setenv("AUX4_SLACK_TOKEN_FILE", login)
	call := func(action string, args ...string) map[string]any {
		cmd := exec.Command("aux4", append([]string{"slack", "bot", action, "--workspace", team}, args...)...)
		cmd.Dir = "../package"
		cmd.Stderr = os.Stderr
		result, err := cmd.Output()
		if err != nil {
			t.Fatalf("%s failed: %v", action, err)
		}
		var data map[string]any
		if json.Unmarshal(result, &data) != nil || data["workspace"] != team {
			t.Fatalf("unexpected %s result", action)
		}
		if _, err := os.Lstat(login); !os.IsNotExist(err) {
			t.Fatal("active login changed")
		}
		return data
	}
	id := ""
	t.Cleanup(func() {
		b, err := os.ReadFile(file)
		if os.IsNotExist(err) {
			os.RemoveAll(dir)
			return
		}
		var saved struct{ AppID, Workspace string }
		if err != nil || json.Unmarshal(b, &saved) != nil || saved.Workspace != team || !regexp.MustCompile("^A[A-Z0-9]+$").MatchString(saved.AppID) || id != "" && id != saved.AppID {
			t.Fatalf("cannot verify test app, inspect %s", file)
		}
		t.Logf("Cleaning up %s in %s", saved.AppID, team)
		if call("delete", "--appId", saved.AppID, "--yes")["deleted"] != true {
			t.Fatalf("cleanup failed, inspect %s", file)
		}
		os.RemoveAll(dir)
	})
	icon := []string{}
	if v := os.Getenv("SLACK_TEST_ICON"); v != "" {
		icon = []string{"--icon", v}
	}
	name := filepath.Base(dir)
	created := call("create", append([]string{"--name", name, "--credentialsFile", file}, icon...)...)
	id, _ = created["appId"].(string)
	if !regexp.MustCompile("^A[A-Z0-9]+$").MatchString(id) {
		t.Fatal("missing app ID")
	}
	for _, k := range []string{"botToken", "botId", "userId", "signingSecret"} {
		if s, _ := created[k].(string); s == "" {
			t.Fatalf("missing %s", k)
		}
	}
	if call("update", append([]string{"--appId", id, "--name", name + "-edit"}, icon...)...)["updated"] != true {
		t.Fatal("update failed")
	}
	if call("uninstall", "--appId", id, "--credentialsFile", file, "--yes")["uninstalled"] != true {
		t.Fatal("uninstall failed")
	}
	installed := call("install", "--appId", id, "--credentialsFile", file)
	if installed["appId"] != id || installed["botToken"] == nil {
		t.Fatal("reinstall failed")
	}
}
