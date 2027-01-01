package contentpacks

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"nethernet-multi-server/internal/config"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

type RuntimeState struct {
	Running bool
	Started time.Time
}
type PackEvidence struct {
	Log     string `json:"log"`
	Current bool   `json:"current"`
	Version [3]int `json:"version"`
}
type ReconcileIssue struct {
	ServerID string `json:"server_id"`
	Path     string `json:"path,omitempty"`
	Message  string `json:"message"`
}
type ReconcileReport struct {
	Scanned          time.Time        `json:"scanned"`
	Items            []InventoryItem  `json:"items"`
	Issues           []ReconcileIssue `json:"issues"`
	SystemComponents int              `json:"system_components"`
}
type liveActivation struct {
	activation
	Raw json.RawMessage
}
type liveWorld struct {
	server   config.Server
	packs    map[string][]StoredPack
	active   map[PackType][]liveActivation
	data     map[string][]byte
	hashes   map[string]string
	issues   []ReconcileIssue
	fatal    bool
	loaded   map[string]PackEvidence
	failures map[string]string
	runtime  RuntimeState
	systems  int
}

func digest(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func readOptional(path string) ([]byte, error) {
	b, e := os.ReadFile(path)
	if os.IsNotExist(e) {
		return nil, nil
	}
	return b, e
}
func (m *Manager) SetRuntimeReader(f func(string) RuntimeState) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.runtime = f
	m.lastReconciled = time.Time{}
}
func (w *liveWorld) issue(path, msg string) {
	w.issues = append(w.issues, ReconcileIssue{w.server.EffectiveID(), path, msg})
}
func activationName(typ PackType) string { return "world_" + string(typ) + "_packs.json" }
func (w *liveWorld) selection(id string) (liveActivation, PackType, bool) {
	for _, typ := range []PackType{Behavior, Resource} {
		for _, a := range w.active[typ] {
			if strings.EqualFold(a.PackID, id) {
				return a, typ, true
			}
		}
	}
	return liveActivation{}, "", false
}
func (w *liveWorld) installed(id string, version [3]int) (StoredPack, bool) {
	var matches []StoredPack
	for _, p := range w.packs[id] {
		if p.Version == version {
			matches = append(matches, p)
		}
	}
	if len(matches) == 1 {
		return matches[0], true
	}
	return StoredPack{}, false
}
func builtinDirectory(name string) bool {
	return name == "vanilla" || strings.HasPrefix(name, "vanilla_") || name == "chemistry" || strings.HasPrefix(name, "chemistry_") || name == "editor" || name == "editor-annotations" || strings.HasPrefix(name, "experimental_") || name == "offhand_parity" || name == "server_editor_library" || name == "server_library" || name == "server_ui_library"
}

func isEnginePack(path string) bool {
	b, err := os.ReadFile(filepath.Join(path, "manifest.json"))
	if err != nil {
		return false
	}
	var v struct {
		Header struct {
			Name string `json:"name"`
		} `json:"header"`
	}
	if json.Unmarshal(b, &v) != nil {
		return false
	}
	n := v.Header.Name
	return n == "pack.name" || strings.HasPrefix(n, "resourcePack.") || n == "Chemistry" || n == "Editor Annotations Behavior Pack" || n == "Experimental Creator Cameras" || n == "Nether Spawning Rebalancing" || n == "Vanilla Voxel Shapes" || n == "Villager Trade Rebalancing" || n == "Drop 4 of 2026" || n == "offhand_parity" || n == "Server Editor Library" || strings.HasPrefix(n, "@minecraft/") || n == "Minecraft Texture Pack"
}
func (m *Manager) scanWorld(s config.Server) *liveWorld {
	w := &liveWorld{server: s, packs: map[string][]StoredPack{}, active: map[PackType][]liveActivation{}, data: map[string][]byte{}, hashes: map[string]string{}, loaded: map[string]PackEvidence{}, failures: map[string]string{}}
	if m.runtime != nil {
		w.runtime = m.runtime(s.EffectiveID())
	}
	if s.Process == nil {
		return w
	}
	for _, typ := range []PackType{Behavior, Resource} {
		file := filepath.Join(s.Process.WorldDirectory, activationName(typ))
		b, err := readOptional(file)
		w.data[file] = b
		w.hashes[file] = digest(b)
		if err != nil {
			w.issue(file, err.Error())
			w.fatal = true
			continue
		}
		var rows []json.RawMessage
		if len(b) > 0 {
			if err = json.Unmarshal(b, &rows); err != nil {
				w.issue(file, "invalid activation JSON: "+err.Error())
				w.fatal = true
				continue
			}
		}
		seen := map[string]bool{}
		for _, raw := range rows {
			var a struct {
				ID      string          `json:"pack_id"`
				Version manifestVersion `json:"version"`
			}
			if err = json.Unmarshal(raw, &a); err != nil || a.ID == "" {
				w.issue(file, "invalid activation entry")
				w.fatal = true
				continue
			}
			a.ID = strings.ToLower(a.ID)
			if seen[a.ID] {
				w.issue(file, "duplicate activation UUID: "+a.ID)
				w.fatal = true
			}
			seen[a.ID] = true
			w.active[typ] = append(w.active[typ], liveActivation{activation{a.ID, [3]int(a.Version)}, append(json.RawMessage(nil), raw...)})
		}
		root := filepath.Join(s.Process.WorkingDirectory, string(typ)+"_packs")
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				if !os.IsNotExist(walkErr) {
					w.issue(path, walkErr.Error())
				}
				return nil
			}
			if d.Type()&os.ModeSymlink != 0 {
				w.issue(path, "symlink/reparse entry not followed")
				if d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() && path != root {
				if strings.HasPrefix(d.Name(), ".nethernet-") || d.Name() == "backups" || d.Name() == ".git" || d.Name() == "node_modules" || strings.HasSuffix(d.Name(), ".tmp") {
					return filepath.SkipDir
				}
				// Engine-provided historical/experimental packs are not user add-ons.
				if filepath.Dir(path) == root && builtinDirectory(d.Name()) && isEnginePack(path) {
					if _, e := os.Stat(filepath.Join(path, "manifest.json")); e == nil {
						w.systems++
					}
					return filepath.SkipDir
				}
			}
			if d.IsDir() || d.Name() != "manifest.json" {
				return nil
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				w.issue(path, err.Error())
				return nil
			}
			p, err := parseManifest(raw, "")
			if err != nil {
				w.issue(path, err.Error())
				return nil
			}
			sp := StoredPack{Pack: p, InstalledPath: filepath.Dir(path)}
			localizeStoredPack(&sp)
			if p.Type != typ {
				w.issue(path, "manifest type does not match pack directory")
			}
			w.packs[p.UUID] = append(w.packs[p.UUID], sp)
			w.hashes[path] = digest(raw)
			return nil
		})
		if err != nil && !os.IsNotExist(err) {
			w.issue(root, err.Error())
		}
	}
	m.scanStartup(w)
	return w
}

var packStackPattern = regexp.MustCompile(`Pack Stack - \[\d+\] .*?\(id: ([0-9a-fA-F-]+), version: ([0-9.]+)\)`)

func (m *Manager) scanStartup(w *liveWorld) {
	if w.server.Process == nil {
		return
	}
	dir := w.server.Process.LogDirectory
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), "-bedrock.log") {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	if len(names) == 0 {
		return
	}
	name := names[len(names)-1]
	file := filepath.Join(dir, name)
	f, err := os.Open(file)
	if err != nil {
		return
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 8<<20))
	if err != nil {
		return
	}
	current := false
	if started, err := time.ParseInLocation("20060102-150405", strings.TrimSuffix(name, "-bedrock.log"), time.Local); err == nil && w.runtime.Running && !w.runtime.Started.IsZero() {
		delta := started.Sub(w.runtime.Started)
		current = delta < 2*time.Second && delta > -2*time.Second
	}
	for _, line := range strings.Split(string(b), "\n") {
		if match := packStackPattern.FindStringSubmatch(line); len(match) > 0 {
			var v manifestVersion
			if json.Unmarshal([]byte(fmt.Sprintf("%q", match[2])), &v) == nil {
				w.loaded[strings.ToLower(match[1])] = PackEvidence{file, current, [3]int(v)}
			}
		}
		if strings.Contains(line, " ERROR]") || strings.Contains(line, "[Error]") {
			assigned := false
			for id := range w.packs {
				if strings.Contains(strings.ToLower(line), id) {
					w.failures[id] = strings.TrimSpace(line)
					assigned = true
				}
			}
			if !assigned {
				w.issue(file, "unattributed startup error: "+strings.TrimSpace(line))
			}
		}
	}
}
