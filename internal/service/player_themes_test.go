package service

import (
	"context"
	"encoding/json"
	"errors"
	"nethernet-multi-server/internal/accounts"
	"nethernet-multi-server/internal/accountstore"
	"nethernet-multi-server/internal/playerthemes"
	"path/filepath"
	"testing"
)

func TestOfflineKnownPlayersCanSetThemesBeforeJoiningEachWorld(t *testing.T) {
	root := t.TempDir()
	registry := accountstore.New(filepath.Join(root, "accounts.json"), plainProtector{})
	if err := registry.Save(accountstore.Snapshot{Version: 1,
		Accounts: []accountstore.Account{{ID: "helper", Gamertag: "Helper is not a player", XUID: "999"}},
		Players:  []accountstore.PlayerMapping{{ConsoleXUID: "101", ConsoleGamertag: "Renamed player"}, {ConsoleXUID: "102", ConsoleGamertag: "Offline player"}, {ConsoleXUID: "invalid", ConsoleGamertag: "Invalid identity"}},
	}); err != nil {
		t.Fatal(err)
	}
	manager, err := accounts.NewManager(registry)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "themes.json")
	s, _ := playerthemes.Open(path, []string{"test", "survival"})
	s.Observe("test", "101", "Previous name")
	s.Set("test", "101", true)
	c := NewController(registry, manager, nil)
	c.SetPlayerThemes(s, func() error { return nil })
	for _, server := range []string{"test", "survival"} {
		result, err := c.Handle(context.Background(), "players.theme.list", json.RawMessage(`{"server_id":"`+server+`"}`))
		if err != nil {
			t.Fatal(err)
		}
		rows := result.([]playerthemes.Player)
		if len(rows) != 2 || rows[0].XUID != "102" || rows[1].Gamertag != "Renamed player" || rows[0].Dark || rows[1].Dark != (server == "test") {
			t.Fatalf("wrong offline roster for %s: %+v", server, rows)
		}
	}
	if len(s.List("survival")) != 0 {
		t.Fatal("reading roster must not write theme settings")
	}
	if _, err := c.Handle(context.Background(), "players.theme.set", json.RawMessage(`{"server_id":"survival","xuid":"102","dark":true}`)); err != nil {
		t.Fatal("offline setting failed", err)
	}
	reopened, _ := playerthemes.Open(path, []string{"test", "survival"})
	if !reopened.Dark("survival", "102") || reopened.Dark("test", "102") || !reopened.Dark("test", "101") {
		t.Fatal("offline preference was lost, leaked or reset")
	}
	for _, id := range []string{"999", "1000", "invalid"} {
		if _, err := c.Handle(context.Background(), "players.theme.set", json.RawMessage(`{"server_id":"survival","xuid":"`+id+`","dark":true}`)); err == nil {
			t.Fatal("non-player accepted", id)
		}
	}
}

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
