package playerthemes

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPreferencesSurviveRestartRenameAndStayWorldScoped(t *testing.T) {
	path := filepath.Join(t.TempDir(), "themes.json")
	s, err := Open(path, []string{"test", "survival"})
	if err != nil {
		t.Fatal(err)
	}
	if s.Dark("test", "101") {
		t.Fatal("must default Light")
	}
	if err = s.Set("test", "101", true); err == nil {
		t.Fatal("unknown identity accepted")
	}
	for _, id := range []string{"101", "102"} {
		if err = s.Observe("test", id, "Player"+id); err != nil {
			t.Fatal(err)
		}
	}
	if err = s.Set("test", "101", true); err != nil {
		t.Fatal(err)
	}
	if s.Dark("test", "102") || s.Dark("survival", "101") {
		t.Fatal("preference leaked")
	}
	if err = s.Observe("test", "101", "Renamed"); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path, []string{"test", "survival"})
	if err != nil {
		t.Fatal(err)
	}
	if !s.Dark("test", "101") || s.List("test")[1].Gamertag != "Renamed" {
		t.Fatal("rename/restart lost preference or name")
	}
	if err = s.Set("test", "101", false); err != nil {
		t.Fatal(err)
	}
	if err = s.Set("test", "102", true); err != nil {
		t.Fatal(err)
	}
	s, err = Open(path, []string{"test", "survival"})
	if err != nil || s.Dark("test", "101") || !s.Dark("test", "102") {
		t.Fatal("reverse/restart failed", err)
	}
}

func TestLegacyMigrationIdempotentAndAtomic(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "dark-mode-xuids.txt")
	if err := os.WriteFile(legacy, []byte("\xef\xbb\xbf101\n# existing opt-in\n102\n"), 0600); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(filepath.Join(root, "themes.json"), []string{"test"})
	if err := s.Migrate("test", legacy); err != nil {
		t.Fatal(err)
	}
	if !s.Dark("test", "101") || !s.Dark("test", "102") {
		t.Fatal("lost legacy opt-ins")
	}
	if err := s.Set("test", "101", false); err != nil {
		t.Fatal(err)
	}
	s, _ = Open(filepath.Join(root, "themes.json"), []string{"test"})
	if err := s.Migrate("test", legacy); err != nil || s.Dark("test", "101") {
		t.Fatal("reimport reset explicit Light", err)
	}
	if _, err := os.Stat(legacy + ".migrated"); err != nil {
		t.Fatal("legacy not retained", err)
	}
	bad := filepath.Join(root, "bad.txt")
	os.WriteFile(bad, []byte("101\nnot-an-xuid"), 0600)
	s2, _ := Open(filepath.Join(root, "other.json"), []string{"test"})
	if err := s2.Migrate("test", bad); err == nil || s2.Dark("test", "101") {
		t.Fatal("partial invalid migration")
	}
}

func TestFailedWriteDoesNotChangeLivePreference(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings", "themes.json")
	s, _ := Open(path, []string{"test"})
	if err := s.Observe("test", "101", "Player"); err != nil {
		t.Fatal(err)
	}
	os.Mkdir(path+".tmp", 0700)
	if err := s.Set("test", "101", true); err == nil || s.Dark("test", "101") {
		t.Fatal("failed save changed live state")
	}
	if err := s.Observe("test", "invalid", "Name"); err == nil {
		t.Fatal("invalid XUID accepted")
	}
	if err := s.Observe("missing", "101", "Name"); err == nil {
		t.Fatal("invalid world accepted")
	}
}
