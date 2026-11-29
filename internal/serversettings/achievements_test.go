package serversettings

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/sandertv/gophertunnel/minecraft/nbt"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/migration"
)

func achievementFixture(t *testing.T) (*Manager, string, string, []byte) {
	t.Helper()
	root := t.TempDir()
	world := filepath.Join(root, "worlds", "World")
	if e := os.MkdirAll(filepath.Join(world, "db"), 0700); e != nil {
		t.Fatal(e)
	}
	payload, e := nbt.MarshalEncoding(map[string]any{"hasBeenLoadedInCreative": byte(1), "commandsEnabled": byte(1), "cheatsEnabled": byte(1), "GameType": int32(1), "RandomSeed": int64(123456789), "untouched": map[string]any{"str": "keep", "list": []int32{1, 2, 3}, "float": float32(1.5), "bytes": []byte{1, 2, 3}}}, nbt.LittleEndian)
	if e != nil {
		t.Fatal(e)
	}
	header := make([]byte, 8)
	binary.LittleEndian.PutUint32(header, 10)
	binary.LittleEndian.PutUint32(header[4:], uint32(len(payload)))
	original := append(header, payload...)
	level := filepath.Join(world, "level.dat")
	props := filepath.Join(root, "server.properties")
	os.WriteFile(level, original, 0600)
	os.WriteFile(filepath.Join(world, "db", "world.ldb"), []byte("building and inventory bytes"), 0600)
	os.WriteFile(props, []byte("# preserve\ngamemode=creative\nallow-cheats=true\nserver-port=19136\n"), 0600)
	m, e := NewManager(filepath.Join(t.TempDir(), "settings"), []config.Server{{ID: "survival", Process: &config.Process{WorkingDirectory: root, WorldDirectory: world}}})
	if e != nil {
		t.Fatal(e)
	}
	return m, level, props, original
}
func TestAchievementToggleBacksUpAndPreservesWorld(t *testing.T) {
	m, level, props, original := achievementFixture(t)
	ctx := context.Background()
	result, e := m.SetAchievements(ctx, "survival", true)
	if e != nil {
		t.Fatal(e)
	}
	if !result.Enabled || result.Backup == "" {
		t.Fatal(result)
	}
	if _, e = migration.VerifyArchive(ctx, result.Backup); e != nil {
		t.Fatal(e)
	}
	current, _ := os.ReadFile(level)
	before, _ := readAchievementNBT(original)
	after, e := readAchievementNBT(current)
	if e != nil || !after.enabled() {
		t.Fatalf("flags: %v", e)
	}
	// Every byte outside the four allowlisted value locations must survive.
	allowed := map[int]bool{}
	for key, at := range before.fields {
		size := 1
		if key == "GameType" {
			size = 4
		}
		for j := 0; j < size; j++ {
			allowed[at+j] = true
		}
	}
	for i, b := range original {
		if !allowed[i] && current[i] != b {
			t.Fatalf("unrelated NBT changed at %d", i)
		}
	}
	db, _ := os.ReadFile(filepath.Join(filepath.Dir(level), "db", "world.ldb"))
	if string(db) != "building and inventory bytes" {
		t.Fatal("world database changed")
	}
	p, _ := os.ReadFile(props)
	values := parseProperties(string(p))
	if values["gamemode"] != "survival" || values["allow-cheats"] != "false" || values["force-gamemode"] != "true" || values["server-port"] != "19136" {
		t.Fatal(string(p))
	}
	status, e := m.Achievements("survival")
	if e != nil || !status.Enabled {
		t.Fatal(status, e)
	}
	if _, e = m.SetAchievements(ctx, "survival", false); e != nil {
		t.Fatal(e)
	}
	status, e = m.Achievements("survival")
	if e != nil || status.Enabled {
		t.Fatal(status, e)
	}
}

func TestAchievementStatusDetectsExternallySavedChangesWithoutWriting(t *testing.T) {
	m, level, _, _ := achievementFixture(t)
	if _, err := m.SetAchievements(context.Background(), "survival", true); err != nil {
		t.Fatal(err)
	}
	on, err := m.Achievements("survival")
	if err != nil || !on.Enabled || on.CheckedAt.IsZero() || on.SavedAt.IsZero() {
		t.Fatal(on, err)
	}
	b, _ := os.ReadFile(level)
	n, _ := readAchievementNBT(b)
	n.b[n.fields["hasBeenLoadedInCreative"]] = 1
	if err := os.WriteFile(level, n.b, 0600); err != nil {
		t.Fatal(err)
	}
	off, err := m.Achievements("survival")
	if err != nil || off.Enabled {
		t.Fatal("external change missed", off, err)
	}
	after, _ := os.ReadFile(level)
	if !bytes.Equal(after, n.b) {
		t.Fatal("status check changed world metadata")
	}
}
func TestAchievementInvalidAndCancelledChangesAreReadOnly(t *testing.T) {
	m, level, props, original := achievementFixture(t)
	p, _ := os.ReadFile(props)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := m.SetAchievements(ctx, "survival", true); e == nil {
		t.Fatal("cancelled change accepted")
	}
	a, _ := os.ReadFile(level)
	b, _ := os.ReadFile(props)
	if !bytes.Equal(a, original) || !bytes.Equal(b, p) {
		t.Fatal("cancelled operation changed settings")
	}
	for _, data := range [][]byte{original[:12], append(append([]byte{}, original...), 1), bytes.Repeat([]byte{0}, 20)} {
		if _, e := readAchievementNBT(data); e == nil {
			t.Fatal("invalid NBT accepted")
		}
	}
}
func TestAchievementInterruptedChangeRestoresOnlyMetadata(t *testing.T) {
	m, level, props, original := achievementFixture(t)
	p, _ := os.ReadFile(props)
	backup := filepath.Join(m.root, "backups", "achievements", "survival", "test")
	os.MkdirAll(backup, 0700)
	os.WriteFile(filepath.Join(backup, "level.dat"), original, 0600)
	os.WriteFile(filepath.Join(backup, "server.properties"), p, 0600)
	n, _ := readAchievementNBT(original)
	updated := n.set(true)
	os.WriteFile(level, updated, 0600)
	tx := achievementTransaction{backup, achievementHash(original), achievementHash(p), achievementHash(updated), achievementHash([]byte("new properties"))}
	record, _ := json.Marshal(tx)
	os.WriteFile(m.achievementJournal("survival"), record, 0600)
	if _, e := m.Achievements("survival"); e == nil {
		t.Fatal("unfinished operation concealed")
	}
	if e := m.RecoverAchievements("survival"); e != nil {
		t.Fatal(e)
	}
	b, _ := os.ReadFile(level)
	if !bytes.Equal(b, original) {
		t.Fatal("level.dat not restored")
	}
	os.WriteFile(m.achievementJournal("survival"), record, 0600)
	os.WriteFile(level, []byte("external modification"), 0600)
	if e := m.RecoverAchievements("survival"); e == nil {
		t.Fatal("unexpected external changes overwritten")
	}
}
