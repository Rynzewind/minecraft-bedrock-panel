package contentpacks

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type activation struct {
	PackID  string `json:"pack_id"`
	Version [3]int `json:"version"`
}

type backupEntry struct {
	SHA256     string `json:"sha256,omitempty"`
	Path       string `json:"path"`
	BackupPath string `json:"backup_path"`
	Directory  bool   `json:"directory"`
	Existed    bool   `json:"existed"`
}

type backupManifest struct {
	ServerID string        `json:"server_id"`
	Created  time.Time     `json:"created"`
	Entries  []backupEntry `json:"entries"`
}

func (m *Manager) Apply(serverID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.applyLiveLocked(serverID)
}

func backupPath(source, destination string, directory bool) (backupEntry, error) {
	entry := backupEntry{Path: source, BackupPath: destination, Directory: directory}
	info, err := os.Stat(source)
	if errors.Is(err, os.ErrNotExist) {
		return entry, nil
	}
	if err != nil {
		return entry, err
	}
	entry.Existed = true
	if info.IsDir() {
		entry.Directory = true
	}
	if entry.Directory {
		if !info.IsDir() {
			return entry, fmt.Errorf("expected directory at %s", source)
		}
		return entry, copyDirectory(source, destination)
	}
	if info.IsDir() {
		return entry, nil
	}
	if err = os.MkdirAll(filepath.Dir(destination), 0o750); err != nil {
		return entry, err
	}
	b, err := os.ReadFile(source)
	if err != nil {
		return entry, err
	}
	return entry, os.WriteFile(destination, b, 0o600)
}

func restoreBackup(manifest backupManifest) error {
	var failures []string
	for i := len(manifest.Entries) - 1; i >= 0; i-- {
		entry := manifest.Entries[i]
		if err := os.RemoveAll(entry.Path); err != nil {
			failures = append(failures, err.Error())
			continue
		}
		if !entry.Existed {
			continue
		}
		var err error
		if entry.Directory {
			err = copyDirectory(entry.BackupPath, entry.Path)
		} else {
			var b []byte
			b, err = os.ReadFile(entry.BackupPath)
			if err == nil {
				err = os.MkdirAll(filepath.Dir(entry.Path), 0o750)
			}
			if err == nil {
				err = os.WriteFile(entry.Path, b, 0o600)
			}
		}
		if err != nil {
			failures = append(failures, err.Error())
		}
	}
	if len(failures) > 0 {
		return errors.New(strings.Join(failures, "; "))
	}
	return nil
}

func cloneEnabled(in map[string]map[string]bool) map[string]map[string]bool {
	out := make(map[string]map[string]bool, len(in))
	for server, values := range in {
		out[server] = make(map[string]bool, len(values))
		for uuid, enabled := range values {
			out[server][uuid] = enabled
		}
	}
	return out
}

func clonePolicies(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for server, required := range in {
		out[server] = required
	}
	return out
}

func setProperty(filename, key, value string) error {
	b, err := os.ReadFile(filename)
	if err != nil {
		return err
	}
	lines := strings.Split(string(b), "\n")
	found := false
	for i, line := range lines {
		if strings.HasPrefix(strings.TrimSpace(line), key+"=") {
			lines[i] = key + "=" + value
			found = true
		}
	}
	if !found {
		lines = append(lines, key+"="+value)
	}
	tmp := filename + ".tmp"
	if err = os.WriteFile(tmp, []byte(strings.Join(lines, "\n")), 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, filename)
}

func readActivations(filename string, managed map[string]bool) []activation {
	b, err := os.ReadFile(filename)
	if err != nil {
		return nil
	}
	var all []activation
	if json.Unmarshal(b, &all) != nil {
		return nil
	}
	out := all[:0]
	for _, a := range all {
		if !managed[a.PackID] {
			out = append(out, a)
		}
	}
	return out
}

func copyDirectory(source, destination string) error {
	return filepath.WalkDir(source, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(source, path)
		if err != nil {
			return err
		}
		dest := filepath.Join(destination, rel)
		if d.IsDir() {
			return os.MkdirAll(dest, 0o750)
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("staged pack contains a symlink")
		}
		in, err := os.Open(path)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(dest, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600)
		if err != nil {
			return err
		}
		_, copyErr := io.Copy(out, in)
		closeErr := out.Close()
		if copyErr != nil {
			return copyErr
		}
		return closeErr
	})
}
