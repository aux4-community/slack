package main

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

type slackDelivery struct {
	Headers map[string]string
	RawBody string
}
type dmConfig struct{ team, app, user, channel, agent, conversation, secret, token string }

var routeName = regexp.MustCompile("^[a-z0-9][a-z0-9-]{0,62}$")
var eventID = regexp.MustCompile("^[A-Za-z0-9]{3,80}$")

// Verify the original body again at the command boundary. No request parameter
// can select a different sender, conversation, machine or token.
func (cfg dmConfig) receive(r io.Reader, now time.Time) (object, error) {
	var d slackDelivery
	if json.NewDecoder(io.LimitReader(r, 2<<20)).Decode(&d) != nil || cfg.secret == "" {
		return nil, errors.New("missing signed Slack envelope")
	}
	headers := map[string]string{}
	for k, v := range d.Headers {
		headers[strings.ToLower(k)] = v
	}
	stamp := headers["x-slack-request-timestamp"]
	t, err := strconv.ParseInt(stamp, 10, 64)
	if err != nil || t < now.Unix()-300 || t > now.Unix()+300 {
		return nil, errors.New("stale Slack delivery")
	}
	mac := hmac.New(sha256.New, []byte(cfg.secret))
	fmt.Fprintf(mac, "v0:%s:%s", stamp, d.RawBody)
	if !hmac.Equal([]byte(headers["x-slack-signature"]), []byte("v0="+hex.EncodeToString(mac.Sum(nil)))) {
		return nil, errors.New("invalid Slack signature")
	}
	body, e := parse([]byte(d.RawBody))
	if e != nil {
		return nil, errors.New("invalid Slack event")
	}
	msg := sub(body, "event")
	if cfg.team == "" || cfg.app == "" || cfg.user == "" || !strings.HasPrefix(cfg.channel, "D") || !routeName.MatchString(cfg.agent) || !routeName.MatchString(cfg.conversation) || cfg.token == "" {
		return nil, errors.New("missing or invalid Slack DM configuration")
	}
	if str(body, "type") != "event_callback" || str(body, "team_id") != cfg.team || str(body, "api_app_id") != cfg.app || !eventID.MatchString(str(body, "event_id")) || str(msg, "type") != "message" || str(msg, "channel_type") != "im" || str(msg, "channel") != cfg.channel || str(msg, "user") != cfg.user || msg["bot_id"] != nil || msg["subtype"] != nil || strings.TrimSpace(str(msg, "text")) == "" {
		return nil, nil
	}
	return body, nil
}
func (c *client) event() (any, error) {
	env := os.Getenv
	cfg := dmConfig{env("SLACK_TEAM_ID"), env("SLACK_APP_ID"), env("SLACK_DM_USER"), env("SLACK_DM_CHANNEL"), env("SLACK_AGENT"), env("SLACK_CONVERSATION"), env("SLACK_SIGNING_SECRET"), env("SLACK_BOT_TOKEN")}
	body, err := cfg.receive(os.Stdin, time.Now())
	if err != nil {
		return nil, err
	}
	if body == nil {
		return object{"status": "ignored"}, nil
	}
	id := str(body, "event_id")
	// Suppress retried events on a warm worker. Use the same client message ID
	// for a delivery retried on a different worker.
	key := sha256.Sum256([]byte(cfg.app + ":" + id))
	marker := fmt.Sprintf("%s/aux4-slack-%x", os.TempDir(), key)
	f, err := os.OpenFile(marker, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return object{"status": "duplicate"}, nil
	}
	if err != nil {
		return nil, err
	}
	f.Close()
	sent := false
	defer func() {
		if !sent {
			os.Remove(marker)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 110*time.Second)
	defer cancel()
	cmd := commandContext(ctx, "aux4", "cloud", cfg.agent, "ask", cfg.conversation)
	cmd.Stdin = strings.NewReader(str(sub(body, "event"), "text"))
	out, err := cmd.Output()
	if err != nil || len(strings.TrimSpace(string(out))) == 0 {
		return nil, errors.New("agent did not return a reply")
	}
	text := strings.TrimSpace(string(out))
	if len([]rune(text)) > 3900 {
		text = string([]rune(text)[:3900]) + "…"
	}
	c.token = cfg.token
	key[6] = (key[6] & 15) | 64
	key[8] = (key[8] & 63) | 128
	mid := fmt.Sprintf("%x-%x-%x-%x-%x", key[:4], key[4:6], key[6:8], key[8:10], key[10:16])
	_, err = c.call("chat.postMessage", "channel", cfg.channel, "text", text, "client_msg_id", mid, "mrkdwn", "false", "unfurl_links", "false", "unfurl_media", "false")
	if err != nil {
		return nil, err
	}
	sent = true
	return object{"status": "replied", "eventId": id}, nil
}
