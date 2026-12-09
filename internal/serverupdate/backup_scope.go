package serverupdate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// History is already retained in place. A software update needs the current
// library state. Active pack assets are already in the full server snapshots;
// the unchanged shared library, candidates and historical copies remain in place.
func copyCurrentContentLibrary(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fs.ErrInvalid
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		if d.IsDir() {
			if rel == "backups" || rel == "uninstall-backups" || rel == "packs" || rel == "update-reviews" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0700)
		}
		return copyVerified(p, filepath.Join(dst, rel))
	})
}

// An interrupted read-only backup may have completed a server snapshot. Reuse
// it only after comparing the entire stopped live tree, configuration, target
// version and downloaded archive identity. Moving the verified snapshot avoids
// repeating tens of thousands of durable writes; nothing is discarded.
func (m *Manager) reuseServerBackup(r Release, archiveHash [32]byte, id, live, destination string) bool {
	previous := m.resume
	if previous == nil || previous.Version != r.Version || !strings.EqualFold(previous.SHA256, hex.EncodeToString(archiveHash[:])) {
		return false
	}
	parent := filepath.Join(m.root, "MultiServer", "backups", "server-updates")
	if filepath.Dir(previous.Backup) != parent || noLinks(previous.Backup) != nil {
		return false
	}
	oldConfig, err := os.ReadFile(filepath.Join(previous.Backup, "config.json"))
	if err != nil {
		return false
	}
	currentConfig, err := os.ReadFile(m.path)
	if err != nil || !bytes.Equal(oldConfig, currentConfig) {
		return false
	}
	source := filepath.Join(previous.Backup, "servers", id)
	if !sameBackupTree(live, source) {
		return false
	}
	if os.MkdirAll(filepath.Dir(destination), 0700) != nil {
		return false
	}
	if os.Rename(source, destination) != nil {
		return false
	}
	// Keep an explicit pointer beside the interrupted snapshot for manual review.
	_ = atomicWrite(filepath.Join(previous.Backup, "server-"+id+"-continued-at.txt"), []byte(destination+"\n"))
	return true
}

func sameBackupTree(live, snapshot string) bool {
	if noLinks(live) != nil || noLinks(snapshot) != nil {
		return false
	}
	count := 0
	err := filepath.WalkDir(live, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return fs.ErrInvalid
		}
		rel, err := filepath.Rel(live, p)
		if err != nil {
			return err
		}
		other := filepath.Join(snapshot, rel)
		if noLinks(other) != nil {
			return fs.ErrInvalid
		}
		if d.IsDir() {
			info, err := os.Stat(other)
			if err != nil {
				return err
			}
			if !info.IsDir() {
				return fs.ErrInvalid
			}
			return nil
		}
		a, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		b, err := os.ReadFile(other)
		if err != nil {
			return err
		}
		if sha256.Sum256(a) != sha256.Sum256(b) {
			return fs.ErrInvalid
		}
		count++
		return nil
	})
	if err != nil {
		return false
	}
	copied := 0
	err = filepath.WalkDir(snapshot, func(_ string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return fs.ErrInvalid
		}
		if !d.IsDir() {
			copied++
		}
		return nil
	})
	return err == nil && count == copied
}
