package service

import (
	"context"
	"encoding/json"
	"errors"
	"nethernet-multi-server/internal/playerthemes"
	"path/filepath"
	"testing"
)

func TestThemeRequestsRequireKnownWorldVerifiedIdentityAndExplicitValue(t *testing.T) {
	s, _ := playerthemes.Open(filepath.Join(t.TempDir(), "settings.json"), []string{"test", "survival"})
	s.Observe("test", "101", "Verified Name")
	c := &Controller{}
	c.SetPlayerThemes(s, func() error { return nil })
	for _, raw := range []string{`{"server_id":"missing","xuid":"101","dark":true}`, `{"server_id":"test","xuid":"999","dark":true}`, `{"server_id":"test","xuid":"101"}`, `{"server_id":"test","xuid":"101","dark":true,"gamertag":"Spoof"}`} {
		if _, err := c.Handle(context.Background(), "players.theme.set", json.RawMessage(raw)); err == nil {
			t.Fatal("invalid request accepted", raw)
		}
	}
	raw := json.RawMessage(`{"server_id":"test","xuid":"101","dark":true}`)
	if _, err := c.Handle(context.Background(), "players.theme.set", raw); err != nil {
		t.Fatal(err)
	}
	if !s.Dark("test", "101") || s.Dark("survival", "101") {
		t.Fatal("world key ignored")
	}
	c.SetPlayerThemes(s, func() error { return errors.New("pack unavailable") })
	if _, err := c.Handle(context.Background(), "players.theme.set", json.RawMessage(`{"server_id":"test","xuid":"101","dark":false}`)); err != nil {
		t.Fatal("Light should work without theme", err)
	}
	if _, err := c.Handle(context.Background(), "players.theme.set", raw); err == nil || s.Dark("test", "101") {
		t.Fatal("missing theme accepted")
	}
}
