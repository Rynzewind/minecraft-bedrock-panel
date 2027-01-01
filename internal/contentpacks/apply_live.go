package contentpacks

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type liveCopy struct {
	Pack                           StoredPack
	Dest, Temp, Old, Before, After string
	Changed                        bool
}
type liveWrite struct {
	Path    string
	Before  []byte
	Existed bool
	After   string
}

func mergeLiveSelection(original []liveActivation, typ PackType, ops []Operation, desired map[string]StoredPack) ([]byte, bool, error) {
	rows := make([]json.RawMessage, 0, len(original)+len(ops))
	seen := map[string]bool{}
	changed := false
	byID := map[string]Operation{}
	for _, op := range ops {
		byID[op.PackUUID] = op
	}
	for _, a := range original {
		op, ok := byID[a.PackID]
		if !ok {
			rows = append(rows, a.Raw)
			continue
		}
		seen[a.PackID] = true
		if !op.Enable {
			changed = true
			continue
		}
		p := desired[op.PackUUID]
		if p.Type != typ {
			return nil, false, fmt.Errorf("pack type changed for %s", p.Name)
		}
		if a.Version == p.Version {
			rows = append(rows, a.Raw)
			continue
		}
		var value map[string]json.RawMessage
		if err := json.Unmarshal(a.Raw, &value); err != nil {
			return nil, false, err
		}
		v, _ := json.Marshal(p.Version)
		value["version"] = v
		b, _ := json.Marshal(value)
		rows = append(rows, b)
		changed = true
	}
	for _, op := range ops {
		if !op.Enable || seen[op.PackUUID] || desired[op.PackUUID].Type != typ {
			continue
		}
		b, _ := json.Marshal(activation{op.PackUUID, desired[op.PackUUID].Version})
		rows = append(rows, b)
		changed = true
	}
	if !changed {
		return nil, false, nil
	}
	b, err := json.MarshalIndent(rows, "", "  ")
	return b, true, err
}
func propertyContent(b []byte, key, value string) []byte {
	lines := strings.Split(string(b), "\n")
	found := false
	for i, line := range lines {
		k, _, ok := strings.Cut(strings.TrimSpace(line), "=")
		if ok && strings.TrimSpace(k) == key {
			lines[i] = key + "=" + value
			found = true
		}
	}
	if !found {
		lines = append(lines, key+"="+value)
	}
	return []byte(strings.Join(lines, "\n"))
}
func insidePackRoot(root, path string) bool {
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != "." && rel != ".." && !filepath.IsAbs(rel) && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
func (m *Manager) applyLiveLocked(server string) (retErr error) {
	s, ok := m.servers[server]
	if !ok || s.Process == nil {
		return fmt.Errorf("server is unconfigured")
	}
	var ops []Operation
	for _, op := range m.state.Pending {
		if op.ServerID == server {
			ops = append(ops, op)
		}
	}
	required, policy := m.state.PendingResourcePolicy[server]
	if len(ops) == 0 && !policy {
		return nil
	}
	if m.runtime != nil && m.runtime(server).Running {
		return fmt.Errorf("stop this server before applying add-on changes")
	}
	// Cooperating deployment tools use this same lock. Non-cooperating writers
	// are checked again after backups and immediately before each atomic replace.
	lockPath := filepath.Join(s.Process.WorkingDirectory, ".nethernet-addon-deploy.lock")
	if err := os.MkdirAll(s.Process.WorkingDirectory, 0700); err != nil {
		return err
	}
	lock, err := os.OpenFile(lockPath, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return fmt.Errorf("another add-on deployment is active: %w", err)
	}
	fmt.Fprintf(lock, "pid=%d time=%s", os.Getpid(), time.Now().UTC().Format(time.RFC3339Nano))
	lock.Close()
	defer os.Remove(lockPath)
	w := m.scanWorld(s)
	if w.fatal {
		return fmt.Errorf("invalid live pack configuration; no changes applied")
	}
	for _, op := range ops {
		expected := m.state.PendingBaselines[server][op.PackUUID]
		actual, e := targetFingerprint(w, op.PackUUID)
		if e != nil {
			return e
		}
		if expected == "" || actual != expected {
			return fmt.Errorf("external changes conflict with staged pack %s; cancel and re-stage after rescan", op.PackUUID)
		}
	}
	properties := filepath.Join(s.Process.WorkingDirectory, "server.properties")
	propBytes, err := readOptional(properties)
	if err != nil {
		return err
	}
	if policy {
		expected := m.state.PendingBaselines[server]["__resource_policy__"]
		if expected == "" || policyFingerprint(propBytes) != expected {
			return fmt.Errorf("pack requirement changed externally; cancel and restage policy")
		}
	}
	desired := map[string]StoredPack{}
	var copies []*liveCopy
	for _, op := range ops {
		if !op.Enable {
			continue
		}
		if op.PackUUID == perPlayerThemeUUID {
			return fmt.Errorf("Dark Mode uses per-player settings")
		}
		if active, _, on := w.selection(op.PackUUID); on && versionGreater(active.Version, op.Version) {
			return fmt.Errorf("refuse stale downgrade of active pack %s", op.PackUUID)
		}
		if existing, ok := w.installed(op.PackUUID, op.Version); ok {
			desired[op.PackUUID] = existing
			continue
		}
		for _, ip := range w.packs[op.PackUUID] {
			if versionGreater(ip.Version, op.Version) {
				return fmt.Errorf("refuse downgrade of installed %s from %s to %s", ip.Name, versionString(ip.Version), versionString(op.Version))
			}
		}
		p, e := m.packAtVersion(op.PackUUID, op.Version)
		if e != nil {
			return e
		}
		raw, e := os.ReadFile(filepath.Join(p.InstalledPath, "manifest.json"))
		if e != nil {
			return e
		}
		manifest, e := parseManifest(raw, "")
		if e != nil || manifest.UUID != op.PackUUID || manifest.Version != op.Version || manifest.Type != p.Type {
			return fmt.Errorf("staged source manifest does not match intended UUID/type/version")
		}
		root := filepath.Join(s.Process.WorkingDirectory, string(p.Type)+"_packs")
		dest := filepath.Join(root, p.UUID)
		if a, _, on := w.selection(p.UUID); on {
			if old, ok := w.installed(p.UUID, a.Version); ok {
				dest = old.InstalledPath
			} else if len(w.packs[p.UUID]) > 0 {
				return fmt.Errorf("ambiguous existing pack %s", p.Name)
			}
		} else if len(w.packs[p.UUID]) == 1 {
			dest = w.packs[p.UUID][0].InstalledPath
		} else if len(w.packs[p.UUID]) > 1 {
			return fmt.Errorf("ambiguous installed versions of %s", p.Name)
		}
		if !insidePackRoot(root, dest) {
			return fmt.Errorf("pack target escapes its server directory")
		}
		before, e := pathFingerprint(dest)
		if e != nil {
			return e
		}
		if before != "absent" && len(w.packs[p.UUID]) == 0 {
			return fmt.Errorf("refuse to overwrite an unrecognised existing directory %s", dest)
		}
		sourceHash, e := pathFingerprint(p.InstalledPath)
		if e != nil {
			return e
		}
		if expected := m.state.PendingBaselines[server][p.UUID+"__source"]; expected == "" || expected != sourceHash {
			return fmt.Errorf("staged source contents changed; cancel and restage %s", p.Name)
		}
		copies = append(copies, &liveCopy{Pack: p, Dest: dest, Before: before, After: sourceHash})
		desired[p.UUID] = p
	}
	// Validate resulting dependencies using each component's own version.
	enabled := map[string][3]int{}
	for _, as := range w.active {
		for _, a := range as {
			enabled[a.PackID] = a.Version
		}
	}
	for _, op := range ops {
		if op.Enable {
			enabled[op.PackUUID] = op.Version
		} else {
			delete(enabled, op.PackUUID)
		}
	}
	for id, v := range enabled {
		p, known := desired[id]
		if !known {
			p, known = w.installed(id, v)
		}
		if !known {
			continue
		}
		for _, dep := range p.Dependencies {
			if dep.UUID != "" {
				dv, on := enabled[dep.UUID]
				if !on || versionGreater(dep.Version, dv) {
					return fmt.Errorf("%s requires enabled dependency %s %s", p.Name, dep.UUID, versionString(dep.Version))
				}
			}
		}
	}
	changes := map[string][]byte{}
	for _, typ := range []PackType{Behavior, Resource} {
		b, changed, e := mergeLiveSelection(w.active[typ], typ, ops, desired)
		if e != nil {
			return e
		}
		if changed {
			changes[filepath.Join(s.Process.WorldDirectory, activationName(typ))] = b
		}
	}
	if policy {
		b := propertyContent(propBytes, "texturepack-required", fmt.Sprint(required))
		if !bytes.Equal(b, propBytes) {
			changes[properties] = b
		}
	}
	backup := filepath.Join(m.root, "backups", server, time.Now().Format("20060102-150405.000000000"))
	if err = os.MkdirAll(backup, 0700); err != nil {
		return err
	}
	manifest := backupManifest{ServerID: server, Created: time.Now()}
	var paths []string
	for path := range changes {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		entry, e := backupPath(path, filepath.Join(backup, "files", filepath.Base(path)), false)
		if e != nil {
			return e
		}
		a, e := pathFingerprint(path)
		if e != nil {
			return e
		}
		b, e := pathFingerprint(entry.BackupPath)
		if e != nil || a != b {
			return fmt.Errorf("configuration backup verification failed")
		}
		entry.SHA256 = a
		manifest.Entries = append(manifest.Entries, entry)
	}
	for i, cp := range copies {
		entry, e := backupPath(cp.Dest, filepath.Join(backup, "packs", fmt.Sprint(i)), true)
		if e != nil {
			return e
		}
		hash, e := pathFingerprint(entry.BackupPath)
		if e != nil || hash != cp.Before {
			return fmt.Errorf("pack backup verification failed")
		}
		entry.SHA256 = hash
		manifest.Entries = append(manifest.Entries, entry)
	}
	b, _ := json.MarshalIndent(manifest, "", "  ")
	if err = os.WriteFile(filepath.Join(backup, "manifest.json"), b, 0600); err != nil {
		return err
	}
	// Stage copies before mutating any live path and verify their exact contents.
	for _, cp := range copies {
		if err = os.MkdirAll(filepath.Dir(cp.Dest), 0700); err != nil {
			return err
		}
		cp.Temp, err = os.MkdirTemp(filepath.Dir(cp.Dest), ".nethernet-stage-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(cp.Temp)
		if err = copyDirectory(cp.Pack.InstalledPath, cp.Temp); err != nil {
			return err
		}
		hash, e := pathFingerprint(cp.Temp)
		if e != nil || hash != cp.After {
			return fmt.Errorf("staged copy verification failed")
		}
	}
	latest := m.scanWorld(s)
	if latest.fatal {
		return fmt.Errorf("live configuration changed during backup; rescan")
	}
	for path, hash := range w.hashes {
		if latest.hashes[path] != hash {
			return fmt.Errorf("external configuration/manifest changed during preparation; rescan")
		}
	}
	for _, op := range ops {
		hash, e := targetFingerprint(latest, op.PackUUID)
		if e != nil || hash != m.state.PendingBaselines[server][op.PackUUID] {
			return fmt.Errorf("external target changed during preparation; rescan")
		}
	}
	var written []liveWrite
	oldState := cloneState(m.state)
	defer func() {
		if retErr == nil {
			return
		}
		m.state = oldState
		var conflicts []string
		for i := len(written) - 1; i >= 0; i-- {
			wr := written[i]
			now, e := readOptional(wr.Path)
			if e != nil || digest(now) != wr.After {
				conflicts = append(conflicts, wr.Path)
				continue
			}
			if wr.Existed {
				if e = os.WriteFile(wr.Path, wr.Before, 0600); e != nil {
					conflicts = append(conflicts, wr.Path)
				}
			} else if e = os.Remove(wr.Path); e != nil && !os.IsNotExist(e) {
				conflicts = append(conflicts, wr.Path)
			}
		}
		for i := len(copies) - 1; i >= 0; i-- {
			cp := copies[i]
			if !cp.Changed {
				continue
			}
			hash, e := pathFingerprint(cp.Dest)
			if e != nil || hash != cp.After {
				conflicts = append(conflicts, cp.Dest)
				continue
			}
			if e = os.RemoveAll(cp.Dest); e == nil && cp.Old != "" {
				e = os.Rename(cp.Old, cp.Dest)
			}
			if e != nil {
				conflicts = append(conflicts, cp.Dest)
			}
		}
		if len(conflicts) > 0 {
			retErr = fmt.Errorf("%w; rollback preserved conflicting external edits; verified backup %s; manual review: %v", retErr, backup, conflicts)
		}
	}()
	for _, cp := range copies {
		hash, e := pathFingerprint(cp.Dest)
		if e != nil || hash != cp.Before {
			return fmt.Errorf("external pack changed before replacement")
		}
		if cp.Before != "absent" {
			cp.Old = cp.Temp + ".old"
			if err = os.Rename(cp.Dest, cp.Old); err != nil {
				return err
			}
		}
		if err = os.Rename(cp.Temp, cp.Dest); err != nil {
			if cp.Old != "" {
				_ = os.Rename(cp.Old, cp.Dest)
			}
			return err
		}
		cp.Changed = true
	}
	for _, path := range paths {
		expected := w.data[path]
		if path == properties {
			expected = propBytes
		}
		now, e := readOptional(path)
		if e != nil || !bytes.Equal(now, expected) {
			return fmt.Errorf("external configuration changed immediately before commit")
		}
		_, e = os.Stat(path)
		existed := e == nil
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return err
		}
		f, e := os.CreateTemp(filepath.Dir(path), ".nethernet-config-")
		if e != nil {
			return e
		}
		tmp := f.Name()
		_, e = f.Write(changes[path])
		if e == nil {
			e = f.Sync()
		}
		closeErr := f.Close()
		if e == nil {
			e = closeErr
		}
		if e != nil {
			os.Remove(tmp)
			return e
		}
		now, e = readOptional(path)
		if e != nil || !bytes.Equal(now, expected) {
			os.Remove(tmp)
			return fmt.Errorf("external configuration changed before atomic rename")
		}
		if e = os.Rename(tmp, path); e != nil {
			os.Remove(tmp)
			return e
		}
		written = append(written, liveWrite{path, append([]byte(nil), expected...), existed, digest(changes[path])})
	}
	if m.state.Enabled == nil {
		m.state.Enabled = map[string]map[string]bool{}
	}
	m.state.Enabled[server] = map[string]bool{}
	if m.state.EnabledVersions == nil {
		m.state.EnabledVersions = map[string]map[string][3]int{}
	}
	m.state.EnabledVersions[server] = enabled
	for id := range enabled {
		m.state.Enabled[server][id] = true
	}
	kept := []Operation{}
	for _, op := range m.state.Pending {
		if op.ServerID != server {
			kept = append(kept, op)
		}
	}
	m.state.Pending = kept
	delete(m.state.PendingResourcePolicy, server)
	delete(m.state.PendingBaselines, server)
	if err = m.save(); err != nil {
		return err
	}
	for _, cp := range copies {
		if cp.Old != "" {
			if err = os.RemoveAll(cp.Old); err != nil && !errors.Is(err, os.ErrNotExist) { /* verified permanent backup remains available */
			}
		}
	}
	return nil
}
