package config

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestDisabledRoundTripKeepsLegacyWorldAndConfig(t *testing.T) {
	cfg := validConfig()
	other := validServer()
	other.ID, other.NetworkID = "test", "42"
	cfg.Servers = append(cfg.Servers, other)
	path := filepath.Join(t.TempDir(), "config.json")
	original, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(original, []byte(`"disabled"`)) {
		t.Fatal("default flag must be omitted")
	}
	if err = os.WriteFile(path, original, 0600); err != nil {
		t.Fatal(err)
	}
	if err = SetServerDisabled(path, "missing", true); err == nil {
		t.Fatal("unknown ID succeeded")
	}
	if b, _ := os.ReadFile(path); !bytes.Equal(original, b) {
		t.Fatal("unknown world changed config")
	}
	for _, disabled := range []bool{true, false} {
		if err = SetServerDisabled(path, other.ID, disabled); err != nil {
			t.Fatal(err)
		}
		loaded, err := Load(path)
		if err != nil {
			t.Fatal(err)
		}
		if loaded.Servers[0].Disabled || loaded.Servers[1].Disabled != disabled {
			t.Fatalf("unexpected flags: %+v", loaded.Servers)
		}
		loaded.Servers[1].Disabled = false
		b, _ := json.Marshal(loaded)
		if !bytes.Equal(original, b) {
			t.Fatal("toggle changed unrelated settings")
		}
	}
	if err = SetServerDisabled(path, cfg.Servers[0].Name, true); err != nil {
		t.Fatal("legacy ID fallback:", err)
	}
	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil || len(entries) != 1 {
		t.Fatalf("unexpected files: %v %v", entries, err)
	}
}
