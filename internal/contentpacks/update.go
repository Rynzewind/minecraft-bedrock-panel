package contentpacks

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"nethernet-multi-server/internal/addonupdates"
	"os"
	"path/filepath"
	"time"
)

type UpdateChange struct {
	UUID, Name string
	Version    [3]int
	Type       PackType
	Actions    map[string]string
}
type UpdatePreview struct {
	Provider          string
	ProjectID, FileID int64
	ID, SHA256        string
	Servers           []string
	Changes           []UpdateChange
	Expires           time.Time
}
type updateReview struct {
	Public            UpdatePreview
	Path, Fingerprint string
	Selected          string
	Engines           map[string][3]int
	Live              string
}

func (m *Manager) fingerprint() string {
	b, _ := json.Marshal(m.state)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func (m *Manager) validateUpdate(in Import, selected string, targets []string, engines map[string][3]int) error {
	if len(targets) == 0 {
		return fmt.Errorf("select at least one server")
	}
	existing := map[string]StoredPack{}
	incoming := map[string]Pack{}
	for _, p := range m.state.Packs {
		existing[p.UUID] = p
	}
	if _, ok := existing[selected]; !ok {
		return fmt.Errorf("select an installed pack")
	}
	for _, p := range in.Packs {
		incoming[p.UUID] = p
		if x, ok := existing[p.UUID]; ok && x.Type != p.Type {
			return fmt.Errorf("pack type changed for %s", p.Name)
		}
		if x, ok := existing[p.UUID]; ok && versionGreater(x.Version, p.Version) {
			return fmt.Errorf("archive downgrades %s", p.Name)
		}
	}
	p, ok := incoming[selected]
	if !ok {
		return fmt.Errorf("archive must contain the selected UUID")
	}
	// Only packs connected by explicit UUID dependencies belong to this review.
	connected := map[string]bool{selected: true}
	for changed := true; changed; {
		changed = false
		for id, p := range incoming {
			for _, d := range p.Dependencies {
				if _, ok := incoming[d.UUID]; ok && (connected[id] || (connected[d.UUID] && existing[id].UUID != "")) && (!connected[id] || !connected[d.UUID]) {
					connected[id] = true
					connected[d.UUID] = true
					changed = true
				}
			}
		}
	}
	for id := range incoming {
		if !connected[id] {
			return fmt.Errorf("archive includes unrelated pack %s; import it separately", id)
		}
	}
	seen := map[string]bool{}
	for _, id := range targets {
		if seen[id] {
			return fmt.Errorf("duplicate target server")
		}
		seen[id] = true
		liveEnabled, liveVersions := m.liveAssignmentsLocked(id)
		if !liveEnabled[selected] {
			return fmt.Errorf("selected pack is disabled on %s; enable it separately before updating this target", id)
		}
		// A world may remain pinned to an older version while others have
		// already updated the shared library. Verify progress on each target.
		if from, known := liveVersions[selected]; !known || !versionGreater(p.Version, from) {
			return fmt.Errorf("archive must be newer than the selected pack on %s", id)
		}
		if _, ok := m.servers[id]; !ok {
			return fmt.Errorf("unknown server")
		}
		for _, o := range m.state.Pending {
			if o.ServerID == id {
				return fmt.Errorf("cancel or apply pending pack changes for %s before reviewing an update", id)
			}
		}
		if _, ok := m.state.PendingResourcePolicy[id]; ok {
			return fmt.Errorf("pending pack policy for %s", id)
		}
		engine, ok := engines[id]
		if !ok {
			return fmt.Errorf("server engine version is unknown")
		}
		for _, p := range incoming {
			if versionGreater(p.MinEngineVersion, engine) {
				return fmt.Errorf("%s requires engine %v", p.Name, p.MinEngineVersion)
			}
			for _, d := range p.Dependencies {
				if d.UUID == "" {
					continue
				}
				v, ok := incoming[d.UUID]
				if ok {
					if versionGreater(d.Version, v.Version) {
						return fmt.Errorf("dependency version missing")
					}
					continue
				}
				pin, enabled := liveVersions[d.UUID]
				if !liveEnabled[d.UUID] || !enabled || versionGreater(d.Version, pin) {
					return fmt.Errorf("required dependency %s is absent from this review or deployed server", d.UUID)
				}
			}
		}
	}
	return nil
}
func (m *Manager) PreviewUpdate(path, selected string, targets []string, engines map[string][3]int) (UpdatePreview, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if e := m.ensureVersions(); e != nil {
		return UpdatePreview{}, e
	}
	st, e := os.Stat(path)
	if e != nil || st.Size() > DefaultLimits.MaxCompressedBytes {
		return UpdatePreview{}, fmt.Errorf("archive is unavailable or exceeds size limit")
	}
	b, e := os.ReadFile(path)
	if e != nil {
		return UpdatePreview{}, e
	}
	token := make([]byte, 16)
	if _, e = rand.Read(token); e != nil {
		return UpdatePreview{}, e
	}
	id := hex.EncodeToString(token)
	dir := filepath.Join(m.root, "update-reviews")
	if e = addonupdates.ProtectStaging(dir); e != nil {
		return UpdatePreview{}, e
	}
	copyPath := filepath.Join(dir, id+".zip")
	if e = os.WriteFile(copyPath, b, 0600); e != nil {
		return UpdatePreview{}, e
	}
	keep := false
	defer func() {
		if !keep {
			os.Remove(copyPath)
		}
	}()
	in, e := inspectArchiveBytes(copyPath, b, DefaultLimits, 0)
	if e != nil {
		return UpdatePreview{}, e
	}
	m.effectiveUpdate(&in)
	if e = m.validateUpdate(in, selected, targets, engines); e != nil {
		return UpdatePreview{}, e
	}
	hash := sha256.Sum256(b)
	p := UpdatePreview{ID: id, SHA256: hex.EncodeToString(hash[:]), Servers: append([]string(nil), targets...), Expires: time.Now().Add(30 * time.Minute)}
	for _, v := range in.Packs {
		change := UpdateChange{UUID: v.UUID, Name: v.Name, Version: v.Version, Type: v.Type, Actions: map[string]string{}}
		for _, server := range targets {
			if m.state.Enabled[server][v.UUID] {
				from, known := m.state.EnabledVersions[server][v.UUID]
				if !known {
					return UpdatePreview{}, fmt.Errorf("deployed companion version is unknown; stage explicitly first")
				}
				if versionGreater(from, v.Version) {
					return UpdatePreview{}, fmt.Errorf("review would downgrade a deployed companion")
				}
				if from == v.Version {
					change.Actions[server] = "retain " + versionString(from)
				} else {
					change.Actions[server] = "update " + versionString(from) + " -> " + versionString(v.Version)
				}
			} else {
				change.Actions[server] = "enable required dependency " + versionString(v.Version)
			}
		}
		p.Changes = append(p.Changes, change)
	}
	if m.previews == nil {
		m.previews = map[string]updateReview{}
	}
	// Bound retained reviews, removing expired files. Reviews never survive helper restart.
	for key, r := range m.previews {
		if time.Now().After(r.Public.Expires) || len(m.previews) >= 16 {
			os.Remove(r.Path)
			delete(m.previews, key)
		}
	}
	engineCopy := map[string][3]int{}
	for k, v := range engines {
		engineCopy[k] = v
	}
	liveHash, hashErr := m.reviewLiveHash(p.Servers, in.Packs)
	if hashErr != nil {
		return UpdatePreview{}, hashErr
	}
	m.previews[id] = updateReview{Public: p, Path: copyPath, Fingerprint: m.fingerprint(), Selected: selected, Engines: engineCopy, Live: liveHash}
	keep = true
	return p, nil
}
func (m *Manager) StageUpdate(id string) error { return m.StageUpdateForEngines(id, nil) }
func (m *Manager) StageUpdateForEngines(id string, engines map[string][3]int) (retErr error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r, ok := m.previews[id]
	if !ok {
		return fmt.Errorf("review is missing; preview the archive again")
	}
	if engines != nil {
		for _, server := range r.Public.Servers {
			v, ok := engines[server]
			if !ok || v != r.Engines[server] {
				return fmt.Errorf("server engine changed; preview again")
			}
		}
	}
	delete(m.previews, id)
	defer os.Remove(r.Path)
	if time.Now().After(r.Public.Expires) || r.Fingerprint != m.fingerprint() {
		return fmt.Errorf("review expired or pack state changed; preview again")
	}
	b, e := os.ReadFile(r.Path)
	if e != nil {
		return e
	}
	hash := sha256.Sum256(b)
	if hex.EncodeToString(hash[:]) != r.Public.SHA256 {
		return fmt.Errorf("review archive changed")
	}
	in, e := inspectArchiveBytes(r.Path, b, DefaultLimits, 0)
	if e != nil {
		return e
	}
	m.effectiveUpdate(&in)
	if e = m.validateUpdate(in, r.Selected, r.Public.Servers, r.Engines); e != nil {
		return e
	}
	liveHash, hashErr := m.reviewLiveHash(r.Public.Servers, in.Packs)
	if hashErr != nil {
		return hashErr
	}
	if liveHash != r.Live {
		return fmt.Errorf("external deployment changed during update review; preview again")
	}
	var newDirs []string
	for _, p := range in.Packs {
		dir, pathErr := m.managedPackPath(p.UUID, p.Version)
		if pathErr != nil {
			return pathErr
		}
		if _, e := os.Stat(dir); os.IsNotExist(e) {
			newDirs = append(newDirs, dir)
		}
	}
	defer func() {
		if retErr != nil {
			for _, dir := range newDirs {
				os.RemoveAll(dir)
				os.RemoveAll(dir + ".tmp")
			}
		}
	}()
	old := cloneState(m.state)
	defer func() {
		if retErr != nil {
			m.state = old
		}
	}()
	for i := range in.Packs {
		in.Packs[i].SourceArchive = r.Path
		if len(in.Packs[i].ArchiveData) == 0 {
			in.Packs[i].ArchiveData = b
		}
	}
	stored, e := m.importInspectedLocked(in.Packs, false)
	if e != nil {
		return e
	}
	for _, server := range r.Public.Servers {
		for _, p := range stored {
			w := m.scanWorld(m.servers[server])
			base, e := targetFingerprint(w, p.UUID)
			if e != nil {
				return e
			}
			m.setBaseline(server, p.UUID, base)
			sourceHash, e := pathFingerprint(p.InstalledPath)
			if e != nil {
				return e
			}
			m.setBaseline(server, p.UUID+"__source", sourceHash)
			m.state.Pending = append(m.state.Pending, Operation{Version: p.Version, ServerID: server, PackUUID: p.UUID, Enable: true, Pinned: true})
		}
	}
	return m.save()
}

func (m *Manager) effectiveUpdate(in *Import) {
	for i, p := range in.Packs {
		for _, old := range m.state.Packs {
			if old.UUID == p.UUID && old.Version == p.Version {
				in.Packs[i] = old.Pack
				break
			}
		}
	}
}
