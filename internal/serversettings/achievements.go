package serversettings

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"nethernet-multi-server/internal/migration"
)

type AchievementStatus struct {
	Enabled   bool      `json:"enabled"`
	Backup    string    `json:"backup,omitempty"`
	Message   string    `json:"message"`
	CheckedAt time.Time `json:"checked_at"`
	SavedAt   time.Time `json:"saved_at"`
}
type achievementTransaction struct {
	Backup                          string
	LevelHash, PropertiesHash       string
	NewLevelHash, NewPropertiesHash string
}

func achievementHash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func regularAchievementPath(path string) error {
	for p := path; ; p = filepath.Dir(p) {
		i, e := os.Lstat(p)
		if e != nil {
			return e
		}
		if i.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return errors.New("world and settings paths must not contain links or reparse points")
		}
		if p == filepath.Dir(p) {
			break
		}
	}
	return nil
}
func (m *Manager) achievementPaths(id string) (string, string, error) {
	s, ok := m.servers[id]
	if !ok || s.Process == nil || s.Process.WorldDirectory == "" {
		return "", "", errors.New("world path is not configured")
	}
	rel, e := filepath.Rel(s.Process.WorkingDirectory, s.Process.WorldDirectory)
	if e != nil || !filepath.IsLocal(rel) || rel == "." {
		return "", "", errors.New("world must be inside its server directory")
	}
	level := filepath.Join(s.Process.WorldDirectory, "level.dat")
	props := filepath.Join(s.Process.WorkingDirectory, "server.properties")
	for _, p := range []string{level, props, m.root} {
		if e = regularAchievementPath(p); e != nil {
			return "", "", e
		}
	}
	return level, props, nil
}
func readAchievementFile(path string) ([]byte, error) {
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, (16<<20)+1))
	if len(b) > 16<<20 {
		return nil, errors.New("world settings file exceeds limit")
	}
	return b, e
}
func (m *Manager) Achievements(id string) (AchievementStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	level, props, e := m.achievementPaths(id)
	if e != nil {
		return AchievementStatus{}, e
	}
	if _, e = os.Stat(m.achievementJournal(id)); e == nil {
		return AchievementStatus{}, errors.New("interrupted achievement change: stop then start the server to restore its backed-up settings")
	} else if !os.IsNotExist(e) {
		return AchievementStatus{}, e
	}
	before, e := os.Stat(level)
	if e != nil {
		return AchievementStatus{}, e
	}
	b, e := readAchievementFile(level)
	if e != nil {
		return AchievementStatus{}, e
	}
	n, e := readAchievementNBT(b)
	if e != nil {
		return AchievementStatus{}, e
	}
	p, e := readAchievementFile(props)
	if e != nil {
		return AchievementStatus{}, e
	}
	v := parseProperties(string(p))
	info, e := os.Stat(level)
	if e != nil {
		return AchievementStatus{}, e
	}
	if !os.SameFile(before, info) || !before.ModTime().Equal(info.ModTime()) || before.Size() != info.Size() {
		return AchievementStatus{}, errors.New("world saved during achievement check; retry")
	}
	return AchievementStatus{Enabled: n.enabled() && !boolValue(v, "allow-cheats", false) && textValue(v, "gamemode", "survival") == "survival", CheckedAt: time.Now().UTC(), SavedAt: info.ModTime().UTC(), Message: "On restores Survival and disables cheats. Off allows cheats for Creative work. Stop this server before applying. Builds and inventories are retained; On forces Survival when players next join."}, nil
}
func (m *Manager) achievementJournal(id string) string {
	return filepath.Join(m.root, "achievement-"+id+".json")
}
func writeAchievementFile(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".achievement-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Sync(); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(name, path)
}

// RecoverAchievements is called only by the supervisor's stopped-server
// pre-start hook. A torn two-file update restores metadata, never world blocks.
func (m *Manager) RecoverAchievements(id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.recoverAchievements(id)
}
func (m *Manager) recoverAchievements(id string) error {
	journal := m.achievementJournal(id)
	b, e := os.ReadFile(journal)
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return e
	}
	var tx achievementTransaction
	if e = json.Unmarshal(b, &tx); e != nil {
		return e
	}
	base := filepath.Join(m.root, "backups", "achievements", id)
	rel, e := filepath.Rel(base, tx.Backup)
	if e != nil || !filepath.IsLocal(rel) || rel == "." {
		return errors.New("invalid achievement recovery path")
	}
	level, props, e := m.achievementPaths(id)
	if e != nil {
		return e
	}
	for _, v := range []struct{ path, name, old, next string }{{level, "level.dat", tx.LevelHash, tx.NewLevelHash}, {props, "server.properties", tx.PropertiesHash, tx.NewPropertiesHash}} {
		backup := filepath.Join(tx.Backup, v.name)
		if e = regularAchievementPath(backup); e != nil {
			return e
		}
		original, e := readAchievementFile(backup)
		if e != nil {
			return e
		}
		current, e := readAchievementFile(v.path)
		if e != nil {
			return e
		}
		h := achievementHash(current)
		if achievementHash(original) != v.old || h != v.old && h != v.next {
			return errors.New("achievement recovery checksum mismatch; preserve the backup for manual review")
		}
	}
	for _, v := range []struct{ path, name string }{{level, "level.dat"}, {props, "server.properties"}} {
		original, e := readAchievementFile(filepath.Join(tx.Backup, v.name))
		if e != nil {
			return e
		}
		if e = writeAchievementFile(v.path, original); e != nil {
			return e
		}
	}
	return os.Remove(journal)
}
func (m *Manager) SetAchievements(ctx context.Context, id string, enabled bool) (AchievementStatus, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.recoverAchievements(id); e != nil {
		return AchievementStatus{}, e
	}
	level, props, e := m.achievementPaths(id)
	if e != nil {
		return AchievementStatus{}, e
	}
	original, e := readAchievementFile(level)
	if e != nil {
		return AchievementStatus{}, e
	}
	n, e := readAchievementNBT(original)
	if e != nil {
		return AchievementStatus{}, e
	}
	properties, e := readAchievementFile(props)
	if e != nil {
		return AchievementStatus{}, e
	}
	updated := n.set(enabled)
	updatedProps := []byte(updateProperties(string(properties), map[string]string{"gamemode": "survival", "allow-cheats": strconv.FormatBool(!enabled), "force-gamemode": strconv.FormatBool(enabled)}))
	if bytes.Equal(original, updated) && bytes.Equal(properties, updatedProps) {
		return AchievementStatus{Enabled: enabled, Message: "Achievement settings already match."}, nil
	}
	backup := filepath.Join(m.root, "backups", "achievements", id, time.Now().UTC().Format("20060102-150405.000000000"))
	if e = os.MkdirAll(backup, 0700); e != nil {
		return AchievementStatus{}, e
	}
	root := m.servers[id].Process.WorkingDirectory
	manifest := migration.Manifest{FormatVersion: migration.FormatVersion, CreatedUTC: time.Now().UTC(), SourceRoot: root}
	add := func(path string) error {
		if e := ctx.Err(); e != nil {
			return e
		}
		if e := regularAchievementPath(path); e != nil {
			return e
		}
		f, e := os.Open(path)
		if e != nil {
			return e
		}
		defer f.Close()
		h := sha256.New()
		size, e := io.Copy(h, f)
		if e != nil {
			return e
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		manifest.Files = append(manifest.Files, migration.FileEntry{Path: filepath.ToSlash(rel), Size: size, SHA256: hex.EncodeToString(h.Sum(nil))})
		return nil
	}
	if e = add(props); e != nil {
		return AchievementStatus{}, e
	}
	e = filepath.WalkDir(filepath.Dir(level), func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e := regularAchievementPath(path); e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		if !d.Type().IsRegular() {
			return errors.New("unsupported world file")
		}
		return add(path)
	})
	if e != nil {
		return AchievementStatus{}, e
	}
	archive := filepath.Join(backup, "world.zip")
	if e = migration.WriteArchive(ctx, root, archive, manifest); e != nil {
		return AchievementStatus{}, e
	}
	if _, e = migration.VerifyArchive(ctx, archive); e != nil {
		return AchievementStatus{}, e
	}
	for name, data := range map[string][]byte{"level.dat": original, "server.properties": properties} {
		if e = os.WriteFile(filepath.Join(backup, name), data, 0600); e != nil {
			return AchievementStatus{}, e
		}
	}
	for path, expected := range map[string][]byte{level: original, props: properties} {
		actual, e := readAchievementFile(path)
		if e != nil || !bytes.Equal(actual, expected) {
			return AchievementStatus{}, errors.New("world settings changed during backup; no changes applied")
		}
	}
	if e = ctx.Err(); e != nil {
		return AchievementStatus{}, e
	}
	tx := achievementTransaction{backup, achievementHash(original), achievementHash(properties), achievementHash(updated), achievementHash(updatedProps)}
	record, _ := json.Marshal(tx)
	if e = writeAchievementFile(m.achievementJournal(id), record); e != nil {
		return AchievementStatus{}, e
	}
	apply := func() error {
		if e := writeAchievementFile(level, updated); e != nil {
			return e
		}
		if e := writeAchievementFile(props, updatedProps); e != nil {
			return e
		}
		return os.Remove(m.achievementJournal(id))
	}
	if e = apply(); e != nil {
		if recovery := m.recoverAchievements(id); recovery != nil {
			return AchievementStatus{}, fmt.Errorf("%v; rollback needs review: %w", e, recovery)
		}
		return AchievementStatus{}, e
	}
	return AchievementStatus{Enabled: enabled, Backup: archive, Message: "Achievement settings applied. Start the server when ready. World blocks and inventories were preserved."}, nil
}
