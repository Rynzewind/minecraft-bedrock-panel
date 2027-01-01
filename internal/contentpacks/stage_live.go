package contentpacks

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const perPlayerThemeUUID = "c273e4b7-3dd8-4926-9fc3-8ef42b4a193f"

func pathFingerprint(path string) (string, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return "absent", nil
	}
	if err != nil {
		return "", err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return "", fmt.Errorf("refuse symlink/reparse path %s", path)
	}
	h := sha256.New()
	if !info.IsDir() {
		f, err := os.Open(path)
		if err != nil {
			return "", err
		}
		defer f.Close()
		if _, err = io.Copy(h, f); err != nil {
			return "", err
		}
		return hex.EncodeToString(h.Sum(nil)), nil
	}
	err = filepath.WalkDir(path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&os.ModeSymlink != 0 {
			return fmt.Errorf("refuse symlink inside pack")
		}
		rel, _ := filepath.Rel(path, p)
		fmt.Fprintf(h, "%d:%s:%t\n", len(rel), rel, d.IsDir())
		if d.IsDir() {
			return nil
		}
		f, e := os.Open(p)
		if e != nil {
			return e
		}
		_, e = io.Copy(h, f)
		f.Close()
		return e
	})
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func targetFingerprint(w *liveWorld, id string) (string, error) {
	parts := []string{id}
	for _, typ := range []PackType{Behavior, Resource} {
		for _, a := range w.active[typ] {
			if a.PackID == id {
				parts = append(parts, string(typ)+string(a.Raw))
			}
		}
	}
	ps := append([]StoredPack(nil), w.packs[id]...)
	sort.Slice(ps, func(i, j int) bool { return ps[i].InstalledPath < ps[j].InstalledPath })
	for _, p := range ps {
		hash, e := pathFingerprint(p.InstalledPath)
		if e != nil {
			return "", e
		}
		parts = append(parts, p.InstalledPath, hash)
	}
	return digest([]byte(strings.Join(parts, "\x00"))), nil
}
func (m *Manager) setBaseline(server, id, value string) {
	if m.state.PendingBaselines == nil {
		m.state.PendingBaselines = map[string]map[string]string{}
	}
	if m.state.PendingBaselines[server] == nil {
		m.state.PendingBaselines[server] = map[string]string{}
	}
	m.state.PendingBaselines[server][id] = value
}
func (m *Manager) capturePolicyBaseline(server string) error {
	s := m.servers[server]
	v := "unconfigured"
	if s.Process != nil {
		b, e := readOptional(filepath.Join(s.Process.WorkingDirectory, "server.properties"))
		if e != nil {
			return e
		}
		v = policyFingerprint(b)
	}
	m.setBaseline(server, "__resource_policy__", v)
	return nil
}
func policyFingerprint(b []byte) string {
	for _, line := range strings.Split(string(b), "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && strings.TrimSpace(k) == "texturepack-required" {
			return digest([]byte(strings.TrimSpace(v)))
		}
	}
	return digest(nil)
}
func (m *Manager) stageLiveLocked(server string, ids []string, enable bool) (retErr error) {
	old := cloneState(m.state)
	defer func() {
		if retErr != nil {
			m.state = old
		}
	}()
	s, ok := m.servers[server]
	if !ok {
		return fmt.Errorf("server not found")
	}
	if len(ids) == 0 {
		return fmt.Errorf("at least one pack is required")
	}
	w := m.scanWorld(s)
	if w.fatal {
		return fmt.Errorf("world configuration is invalid; no changes staged")
	}
	available := map[string]StoredPack{}
	for _, p := range m.state.Packs {
		available[p.UUID] = p
	}
	for id, ps := range w.packs {
		for _, p := range ps {
			if old, ok := available[id]; !ok || versionGreater(p.Version, old.Version) {
				available[id] = p
			}
		}
		if a, _, on := w.selection(id); on {
			if p, ok := w.installed(id, a.Version); ok && !versionGreater(available[id].Version, p.Version) {
				available[id] = p
			}
		}
	}
	linked := map[string]bool{}
	order := []string{}
	for _, id := range ids {
		if id == perPlayerThemeUUID {
			return fmt.Errorf("Dark Mode is selected per player, not through world pack assignments")
		}
		if _, ok := available[id]; !ok {
			return fmt.Errorf("pack %s not found", id)
		}
		if !linked[id] {
			linked[id] = true
			order = append(order, id)
		}
	}
	// Enable dependencies, never unrelated packs that happen to share one. Disable
	// dependents rather than leaving an active pack with a disabled requirement.
	for changed := true; changed; {
		changed = false
		var add []string
		for _, p := range available {
			for _, d := range p.Dependencies {
				if d.UUID == "" {
					continue
				}
				id := ""
				if enable && linked[p.UUID] && !linked[d.UUID] {
					id = d.UUID
				}
				if !enable && linked[d.UUID] && !linked[p.UUID] {
					if _, _, on := w.selection(p.UUID); on {
						id = p.UUID
					}
				}
				if id != "" {
					if _, ok := available[id]; !ok {
						return fmt.Errorf("dependency %s unavailable", id)
					}
					add = append(add, id)
				}
			}
		}
		sort.Strings(add)
		for _, id := range add {
			if !linked[id] {
				linked[id] = true
				order = append(order, id)
				changed = true
			}
		}
	}
	for _, id := range order {
		p := available[id]
		fingerprint, e := targetFingerprint(w, id)
		if e != nil {
			return e
		}
		m.setBaseline(server, id, fingerprint)
		if enable && p.InstalledPath != "" {
			sourceHash, e := pathFingerprint(p.InstalledPath)
			if e != nil {
				return e
			}
			m.setBaseline(server, id+"__source", sourceHash)
		}
		op := Operation{ServerID: server, PackUUID: id, Enable: enable, Version: p.Version, Pinned: true}
		replaced := false
		for i, old := range m.state.Pending {
			if old.ServerID == server && old.PackUUID == id {
				m.state.Pending[i] = op
				replaced = true
				break
			}
		}
		if !replaced {
			m.state.Pending = append(m.state.Pending, op)
		}
	}
	return m.save()
}
