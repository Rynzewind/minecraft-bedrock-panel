package main

import (
	"nethernet-multi-server/internal/playerthemes"
	"testing"
)

func TestThemeCheckboxUsesStableIdentityAndSelectedServer(t *testing.T) {
	m := themeTableModel{serverID: "test", rows: []playerthemes.Player{{XUID: "101", Gamertag: "Original"}, {XUID: "102", Gamertag: "Other", Dark: true}}}
	var server, xuid string
	var dark bool
	m.change = func(s, x string, d bool) error { server, xuid, dark = s, x, d; return nil }
	if err := m.SetChecked(0, true); err != nil || server != "test" || xuid != "101" || !dark {
		t.Fatal("checkbox lost identity/server", err)
	}
	m.rows[0].Gamertag = "Renamed"
	m.serverID = "survival"
	if err := m.SetChecked(0, false); err != nil || server != "survival" || xuid != "101" || dark {
		t.Fatal("rename changed setting key", err)
	}
	if !m.Checked(1) || m.Value(1, 1) != "Other" {
		t.Fatal("per-player checkbox/name missing")
	}
	if err := m.SetChecked(-1, true); err == nil {
		t.Fatal("invalid row accepted")
	}
}
