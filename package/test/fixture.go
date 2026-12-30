// Simulate the Slack provider while exercising the actual aux4 commands.
// Only the provider, browser and token exchange are substituted.
package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var mode = os.Getenv("TEST_MODE")
var scenario = os.Getenv("TEST_CASE")
var real = os.Getenv("REAL_AUX4")

type obj = map[string]any

func check(ok bool) {
	if !ok {
		panic("unexpected fixture request or result")
	}
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func parse(b []byte) obj      { var o obj; must(json.Unmarshal(b, &o)); return o }
func read(path string) []byte { data, e := os.ReadFile(path); must(e); return data }
func call(args ...string) []byte {
	cmd := exec.Command(real, args...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	b, e := cmd.Output()
	if e != nil {
		panic(e)
	}
	return b
}
func callback(state string, status float64) {
	q := obj{"state": state, "code": "grant"}
	if scenario == "denied" {
		delete(q, "code")
		q["error"] = "access_denied"
	}
	b, _ := json.Marshal(q)
	check(parse(call("slack", "bot", "callback", "--query", string(b)))["statusCode"] == status)
}
func approve(raw string) {
	if mode == "loopback" {
		must(os.WriteFile(filepath.Join(os.Getenv("CLOUD_STATE_DIR"), "unexpected-browser"), []byte("1"), 0600))
		panic("unexpected browser launch")
	}
	u, e := url.Parse(raw)
	must(e)
	q := u.Query()
	check(u.Scheme == "https" && u.Host == "slack.com" && u.Path == "/oauth/v2/authorize" && !strings.Contains(raw, "secret") && strings.HasPrefix(q.Get("redirect_uri"), "https://bots.example.org/"))
	if mode == "login" {
		check(q.Has("user_scope") == (os.Getenv("EXPECT_IDENTITY") == "user"))
	} else {
		check(q.Get("team") == "T123" && q.Get("scope") == "chat:write")
	}
	callback(q.Get("state"), 200)
}
func provider(args []string) {
	flags := map[string]string{}
	for i := 2; i+1 < len(args); i++ {
		if strings.HasPrefix(args[i], "--") {
			flags[args[i]] = args[i+1]
		}
	}
	if args[0] == "oauth" && args[1] == "complete" {
		pending := parse(read(flags["--sessionFile"]))
		if mode == "loopback" {
			check(flags["--responseFile"] == "" && pending["redirectUri"] == "http://localhost:9876/callback")
			u, e := url.Parse(pending["url"].(string))
			must(e)
			check(u.Host == "slack.com" && u.Scheme == "https" && u.Query().Get("client_id") == "client" && u.Query().Get("redirect_uri") == pending["redirectUri"] && u.Query().Get("scope") == "chat:write" && !strings.Contains(u.String(), "secret"))
		} else {
			resp := parse(read(flags["--responseFile"]))
			check(resp["state"] == pending["state"] && resp["code"] == "grant")
		}
		must(os.Remove(flags["--sessionFile"]))
		id := "A123"
		if scenario == "wrongApp" {
			id = "A999"
		}
		fmt.Printf(`{"ok":true,"app_id":"%s","team":{"id":"T123"},"access_token":"xoxb-test","authed_user":{"access_token":"xoxp-test"}}`, id)
		return
	}
	if args[0] != "curl" {
		fmt.Print(string(call(args...)))
		return
	}
	method := filepath.Base(args[2])
	var auth any
	body := url.Values{}
	if args[1] == "form" {
		var form struct{ Headers, Form map[string]string }
		must(json.NewDecoder(os.Stdin).Decode(&form))
		auth = form.Headers["Authorization"]
		for k, v := range form.Form {
			body.Set(k, v)
		}
	} else {
		check(args[1] == "request" && flags["--noRedirect"] == "true")
		auth = parse(read(flags["--headerFile"]))["Authorization"]
	}
	if mode == "noProfile" {
		if method == "auth.test" {
			fmt.Print(`{"ok":true,"user_id":"U12","bot_id":"B12"}`)
		} else {
			fmt.Print(`{"ok":false,"error":"missing_scope"}`)
		}
		return
	}
	if mode == "directory" || mode == "lookup" {
		check(auth == "Bearer xoxp-"+mode)
		switch method {
		case "auth.test":
			fmt.Print(`{"ok":true,"team_id":"T42","user_id":"U99"}`)
		case "bots.info":
			if mode == "lookup" {
				check(body.Get("bot") == "B12")
				fmt.Print(`{"ok":true,"bot":{"id":"B12","name":"Build","app_id":"A12","user_id":"U12"}}`)
			} else {
				check(body.Get("bot") == "B2")
				fmt.Print(`{"ok":true,"bot":{"app_id":"A2"}}`)
			}
		case "users.list":
			check(os.Getenv("DIRECT") == "")
			if body.Get("cursor") != "second" {
				fmt.Print(`{"ok":true,"members":[{"id":"U1","is_bot":true,"profile":{"display_name":"Build","bot_id":"B1","api_app_id":"A1"}},{"id":"U3","is_bot":false},{"id":"U4","is_bot":true,"deleted":true}],"response_metadata":{"next_cursor":"second"}}`)
			} else if mode == "lookup" {
				fmt.Print(`{"ok":true,"members":[{"id":"U12","is_bot":true,"name":"Build","profile":{"bot_id":"B12"}}]}`)
			} else {
				fmt.Print(`{"ok":true,"members":[{"id":"U2","is_bot":true,"name":"release","profile":{"bot_id":"B2"}}]}`)
			}
		default:
			panic(method)
		}
		return
	}
	if auth == "Bearer xoxb-test" {
		if method == "apps.uninstall" {
			check(body.Get("client_secret") == "secret")
			if scenario == "denied" {
				fmt.Print(`{"ok":false,"error":"not_allowed"}`)
			} else {
				fmt.Print(`{"ok":true}`)
			}
		} else if scenario == "notBot" {
			fmt.Print(`{"ok":true,"team_id":"T123"}`)
		} else {
			fmt.Print(`{"ok":true,"team_id":"T123","bot_id":"B123","user_id":"U123"}`)
		}
		return
	}
	check(auth == "Bearer config-test")
	manifest := body.Get("manifest")
	switch method {
	case "auth.test":
		fmt.Print(`{"ok":true,"team_id":"T123"}`)
	case "apps.manifest.create":
		if mode == "loopback" {
			check(strings.Contains(manifest, "http://localhost:9876/callback"))
		}
		check(strings.Contains(manifest, "chat:write"))
		if mode == "automatic" || mode == "resume" {
			check(strings.Contains(manifest, "https://bots.example.org/api/slack/oauth/callback"))
		}
		if mode == "support" {
			check(strings.Contains(manifest, "Support") && strings.Contains(manifest, "im:history") && strings.Contains(manifest, `"messages_tab_read_only_enabled":false`))
		}
		fmt.Print(`{"ok":true,"app_id":"A123","credentials":{"client_id":"client","client_secret":"secret","signing_secret":"signature"}}`)
	case "apps.manifest.export":
		check(body.Get("app_id") == "A123")
		if mode == "notBot" {
			fmt.Print(`{"ok":true,"manifest":{"features":{}}}`)
		} else {
			fmt.Print(`{"ok":true,"manifest":{"features":{"bot_user":{"display_name":"Old"}},"display_information":{"name":"Old","description":"Keep"},"oauth_config":{"scopes":{"bot":["chat:write"],"user":["search:read"]}}}}`)
		}
	case "apps.manifest.update":
		check(strings.Contains(manifest, "Keep") && strings.Contains(manifest, "search:read"))
		if mode == "sync" {
			check(strings.Contains(manifest, "New Bot") && strings.Contains(manifest, "message.im"))
		}
		fmt.Print(`{"ok":true}`)
	case "apps.icon.set":
		if mode == "bad" {
			fmt.Print(`{"ok":false,"error":"invalid_icon_size"}`)
			return
		}
		if mode == "local" {
			check(strings.HasPrefix(string(read(strings.TrimPrefix(flags["--upload"], "file="))), "test-image"))
		} else {
			check(strings.Contains(body.Get("url"), "example.org"))
		}
		fmt.Print(`{"ok":true}`)
	case "apps.manifest.delete":
		check(body.Get("app_id") == "A123")
		if mode == "denied" {
			fmt.Print(`{"ok":false,"error":"not_allowed"}`)
		} else {
			fmt.Print(`{"ok":true}`)
		}
	default:
		panic(method)
	}
}
func fixture(args []string) {
	var e error
	real, e = exec.LookPath("aux4")
	must(e)
	dir, e := os.MkdirTemp("", "slack-test-*")
	must(e)
	defer os.RemoveAll(dir)
	for _, key := range []string{"CLOUD_SYNC_URL", "CLOUD_SYNC_TOKEN", "SLACK_CALLBACK_URL", "SLACK_CLIENT_ID", "SLACK_CLIENT_SECRET", "SLACK_USER_TOKEN", "SLACK_BOT_TOKEN"} {
		os.Unsetenv(key)
	}
	login := filepath.Join(dir, "login.json")
	file := filepath.Join(dir, "saved.json")
	os.Setenv("REAL_AUX4", real)
	os.Setenv("CLOUD_STATE_DIR", dir)
	os.Setenv("SLACK_CONFIG_TOKEN", "config-test")
	os.Setenv("AUX4_SLACK_TOKEN_FILE", login)
	os.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	exe, e := os.Executable()
	must(e)
	for _, name := range []string{"aux4", "open", "xdg-open"} {
		must(os.Symlink(exe, filepath.Join(dir, name)))
	}
	switch mode {
	case "loopback":
		os.Setenv("SLACK_CALLBACK_URL", "http://localhost:9876/callback")
	case "link":
		os.Unsetenv("SLACK_CONFIG_TOKEN")
	case "install", "oauth", "split", "login", "automatic", "resume":
		os.Setenv("SLACK_CALLBACK_URL", "https://bots.example.org/api/slack/oauth/callback")
	}
	if mode == "install" || mode == "uninstall" {
		must(os.WriteFile(file, []byte(`{"appId":"A123","workspace":"T123","clientId":"client","clientSecret":"secret","installationToken":"xoxb-test"}`), 0600))
		args = append(args, "--credentialsFile", file)
	}
	if mode == "loopback" || mode == "automatic" || mode == "resume" {
		path := filepath.Join(dir, "slack-apps", "A123.json")
		original := `{"userToken":"unchanged"}`
		must(os.WriteFile(login, []byte(original), 0600))
		result := parse(call("slack", "bot", "create", "--name", "Build Bot", "--wait", fmt.Sprint(mode != "resume")))
		if mode == "resume" {
			check(result["installationRequired"] == true && result["botToken"] == nil)
			approve(result["authorizeUrl"].(string))
			result = parse(call("slack", "bot", "install", "--appId", "A123", "--wait", "false"))
		}
		check(result["botToken"] == "xoxb-test")
		info, err := os.Stat(path)
		must(err)
		check(info.Mode().Perm() == 0600)
		stored := parse(read(path))
		check(stored["installationToken"] == "xoxb-test" && stored["clientSecret"] == "secret" && stored["appId"] == "A123" && stored["workspace"] == "T123")
		check(string(read(login)) == original)
		_, err = os.Stat(filepath.Join(dir, "unexpected-browser"))
		check(os.IsNotExist(err))
		_, err = os.Stat(path + ".pending")
		check(os.IsNotExist(err))
		fmt.Println("Saved verified bot without changing login")
		return
	}
	if mode == "split" {
		first := parse(call("slack", "bot", "create", "--name", "Build Bot", "--wait", "false", "--credentialsFile", file))
		check(first["installationRequired"] == true && first["botToken"] == nil)
		raw := first["authorizeUrl"].(string)
		resume := func() obj {
			return parse(call("slack", "bot", "install", "--appId", "A123", "--wait", "false", "--credentialsFile", file))
		}
		callback("../invalid", 400)
		callback(strings.Repeat("0", 64), 200)
		check(resume()["authorizeUrl"] == raw)
		approve(raw)
		check(resume()["botToken"] == "xoxb-test" && parse(read(file))["installationToken"] == "xoxb-test")
		check(resume()["authorizeUrl"] != raw)
		fmt.Println("Hosted installation verified")
	} else {
		fmt.Print(string(call(append([]string{"slack"}, args...)...)))
	}
	if mode == "login" {
		data := parse(read(login))
		check(data[os.Getenv("EXPECT_IDENTITY")+"Token"] != nil && (data["userToken"] == nil || data["botToken"] == nil))
	} else {
		_, e = os.Stat(login)
		check(os.IsNotExist(e))
	}
}
func main() {
	defer func() {
		if v := recover(); v != nil {
			fmt.Fprintln(os.Stderr, v)
			os.Exit(1)
		}
	}()
	switch filepath.Base(os.Args[0]) {
	case "open", "xdg-open":
		approve(os.Args[1])
	case "aux4":
		provider(os.Args[1:])
	default:
		fixture(os.Args[1:])
	}
}
