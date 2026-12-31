package main

import (
	"crypto/hmac"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestDMEnvelope(t *testing.T) {
	cfg := dmConfig{"T1", "A1", "U1", "D1", "agent-test", "dm-test", "sign", "test"}
	body := object{"type": "event_callback", "team_id": "T1", "api_app_id": "A1", "event_id": "E123"}
	msg := object{"channel": "D1", "user": "U1", "type": "message", "channel_type": "im", "text": "hello"}
	body["event"] = msg
	signed := func() string {
		raw := encode(body)
		m := hmac.New(sha256.New, []byte("sign"))
		fmt.Fprintf(m, "v0:1000:%s", raw)
		return encode(slackDelivery{map[string]string{"X-Slack-Signature": fmt.Sprintf("v0=%x", m.Sum(nil)), "X-Slack-Request-Timestamp": "1000"}, raw})
	}
	now := time.Unix(1000, 0)
	if v, e := cfg.receive(strings.NewReader(signed()), now); v == nil || e != nil {
		t.Fatal(e)
	}
	if _, e := cfg.receive(strings.NewReader(strings.ReplaceAll(signed(), "hello", "other")), now); e == nil {
		t.Fatal("accepted modified message")
	}
	if _, e := cfg.receive(strings.NewReader(signed()), now.Add(301*time.Second)); e == nil {
		t.Fatal("accepted stale message")
	}
	for _, tc := range []struct {
		o    object
		k, v string
	}{{body, "team_id", "T2"}, {body, "api_app_id", "A2"}, {msg, "user", "U2"}, {msg, "channel", "D2"}, {msg, "channel_type", "channel"}, {msg, "bot_id", "B123"}, {msg, "subtype", "message_changed"}} {
		old := tc.o[tc.k]
		tc.o[tc.k] = tc.v
		if v, e := cfg.receive(strings.NewReader(signed()), now); v != nil || e != nil {
			t.Error(tc.k)
		}
		tc.o[tc.k] = old
	}
}
