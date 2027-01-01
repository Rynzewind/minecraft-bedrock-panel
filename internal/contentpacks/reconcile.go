package contentpacks

import (
	"archive/zip"
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

func latestPackWrite(path string, typ PackType) time.Time {
	// Resource assets are served by the frontend pack cache on joins. Avoid
	// repeatedly statting thousands of textures for a backend restart indicator;
	// resource manifest changes still invalidate the backend metadata indicator.
	if typ == Resource {
		if info, e := os.Stat(filepath.Join(path, "manifest.json")); e == nil {
			return info.ModTime()
		}
		return time.Time{}
	}
	var newest time.Time
	_ = filepath.WalkDir(path, func(_ string, d fs.DirEntry, e error) error {
		if e != nil {
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return nil
		}
		if info, e := d.Info(); e == nil && info.ModTime().After(newest) {
			newest = info.ModTime()
		}
		return nil
	})
	return newest
}

func (m *Manager) RunReconciliation(ctx context.Context) {
	_ = m.Reconcile()
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			_ = m.InventoryState()
		}
	}
}

// Reconcile reads live files without importing, activating or restoring packs.
// Every packs.list call uses this same view, including after external deployments.
func (m *Manager) Reconcile() ReconcileReport {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.reconcileLocked()
}
func (m *Manager) reconcileLocked() ReconcileReport {
	report := ReconcileReport{Scanned: time.Now().UTC(), Items: []InventoryItem{}, Issues: []ReconcileIssue{}}
	catalog := map[string]StoredPack{}
	all := map[string]StoredPack{}
	for _, p := range m.state.Packs {
		catalog[p.UUID] = p
		all[p.UUID] = p
	}
	worlds := map[string]*liveWorld{}
	for id, s := range m.servers {
		w := m.scanWorld(s)
		worlds[id] = w
		report.Issues = append(report.Issues, w.issues...)
		report.SystemComponents += w.systems
		for uuid, ps := range w.packs {
			for _, p := range ps {
				if old, ok := all[uuid]; !ok || versionGreater(p.Version, old.Version) || p.Version == old.Version {
					all[uuid] = p
				}
			}
		}
		for typ, as := range w.active {
			for _, a := range as {
				if _, ok := all[a.PackID]; !ok {
					all[a.PackID] = StoredPack{Pack: Pack{UUID: a.PackID, Name: "Missing pack " + a.PackID, Type: typ, Version: a.Version}}
				}
			}
		}
	}
	for uuid, p := range all {
		row := InventoryItem{StoredPack: p, Servers: map[string]AssignmentState{}, Origin: "manager", Scope: "world"}
		if catalog[uuid].UUID == "" {
			row.Origin = "external"
		}
		for id, w := range worlds {
			st := AssignmentState{Status: "disabled", ManagerEnabled: m.state.Enabled[id][uuid], ManagerVersion: m.state.EnabledVersions[id][uuid]}
			if w.server.Process == nil {
				st.Enabled = m.state.Enabled[id][uuid]
				st.Version = m.state.EnabledVersions[id][uuid]
				_, st.VersionKnown = m.state.EnabledVersions[id][uuid]
			} else {
				for _, ip := range w.packs[uuid] {
					st.InstalledVersions = append(st.InstalledVersions, ip.Version)
					st.InstalledPaths = append(st.InstalledPaths, ip.InstalledPath)
					if cp, e := m.packAtVersion(uuid, ip.Version); catalog[uuid].UUID == "" || e != nil {
						st.External = true
					} else {
						b, err := os.ReadFile(filepath.Join(cp.InstalledPath, "manifest.json"))
						if err != nil || digest(b) != w.hashes[filepath.Join(ip.InstalledPath, "manifest.json")] {
							st.External = true
						}
					}
				}
				if a, typ, on := w.selection(uuid); on {
					st.Enabled = true
					st.VersionKnown = true
					st.Version = a.Version
					st.Status = "enabled"
					if len(w.packs[uuid]) == 0 {
						st.Status = "missing"
					} else if ip, ok := w.installed(uuid, a.Version); !ok || ip.Type != typ {
						st.Status = "version-mismatched"
						st.Issues = append(st.Issues, "configured version has no unique matching installed manifest")
					}
				} else if len(st.InstalledVersions) == 1 {
					st.Version = st.InstalledVersions[0]
					st.VersionKnown = true
				}
				if ev, ok := w.loaded[uuid]; ok {
					copy := ev
					st.Evidence = &copy
					v := ev.Version
					st.LoadedVersion = &v
					if ev.Current {
						if st.Enabled && st.Version == v && st.Status == "enabled" {
							st.Status = "loaded"
						} else {
							st.RestartRequired = true
						}
					}
				} else if st.Enabled && w.runtime.Running && p.Type == Behavior && len(w.loaded) > 0 {
					st.RestartRequired = true
					st.Issues = append(st.Issues, "not present in current startup pack-stack evidence")
				}
				if message := w.failures[uuid]; message != "" {
					st.Issues = append(st.Issues, message)
					if st.Evidence != nil && st.Evidence.Current {
						st.Status = "failed"
					}
				}
				if st.Enabled && w.runtime.Running && !w.runtime.Started.IsZero() {
					for _, p := range w.packs[uuid] {
						if latestPackWrite(p.InstalledPath, p.Type).After(w.runtime.Started.Add(2 * time.Second)) {
							st.RestartRequired = true
							st.Issues = append(st.Issues, "installed pack files changed after this backend started")
							break
						}
					}
				}
				if _, known := catalog[uuid]; known {
					if st.Enabled != st.ManagerEnabled {
						st.Issues = append(st.Issues, "saved manager enabled flag differs from live world")
					}
					if st.Enabled && st.Version != st.ManagerVersion {
						st.Issues = append(st.Issues, "saved manager version differs from live world")
					}
				}
				if w.fatal {
					st.Issues = append(st.Issues, "world activation configuration could not be read safely")
				}
			}
			for _, op := range m.state.Pending {
				if op.ServerID == id && op.PackUUID == uuid {
					v := op.Enable
					st.Pending = &v
					st.PendingVersion = op.Version
				}
			}
			if st.External && row.Origin == "manager" {
				row.Origin = "externally modified"
			}
			row.Servers[id] = st
		}
		report.Items = append(report.Items, row)
	}
	m.addPerPlayerInventory(&report)
	groupInventory(report.Items)
	sort.Slice(report.Items, func(i, j int) bool {
		a, b := report.Items[i], report.Items[j]
		if a.GroupName != b.GroupName {
			return strings.ToLower(a.GroupName) < strings.ToLower(b.GroupName)
		}
		return a.UUID < b.UUID
	})
	m.lastReport = report
	m.lastReconciled = time.Now()
	m.reconciledRuntime = map[string]RuntimeState{}
	if m.runtime != nil {
		for id := range m.servers {
			m.reconciledRuntime[id] = m.runtime(id)
		}
	}
	return report
}
func (m *Manager) addPerPlayerInventory(report *ReconcileReport) {
	archive := filepath.Join(filepath.Dir(m.root), "player-themes", "DarkModeTheme.mcpack")
	z, err := zip.OpenReader(archive)
	if err != nil {
		return
	}
	defer z.Close()
	for _, f := range z.File {
		if f.Name != "manifest.json" {
			continue
		}
		r, err := f.Open()
		if err != nil {
			return
		}
		b, err := io.ReadAll(io.LimitReader(r, 1<<20))
		r.Close()
		if err != nil {
			return
		}
		p, err := parseManifest(b, "")
		if err != nil {
			return
		}
		for i := range report.Items {
			if report.Items[i].UUID == p.UUID {
				report.Items[i].Scope = "per-player"
				return
			}
		}
		row := InventoryItem{StoredPack: StoredPack{Pack: p, InstalledPath: archive}, Scope: "per-player", Origin: "per-player", Servers: map[string]AssignmentState{}}
		for id := range m.servers {
			row.Servers[id] = AssignmentState{Status: "per-player", InstalledVersions: [][3]int{p.Version}, InstalledPaths: []string{archive}, Issues: []string{"selected per player; not a world gameplay assignment"}}
		}
		report.Items = append(report.Items, row)
		return
	}
}
func groupInventory(rows []InventoryItem) {
	parent := map[string]string{}
	index := map[string]int{}
	for i, p := range rows {
		parent[p.UUID] = p.UUID
		index[p.UUID] = i
	}
	var find func(string) string
	find = func(id string) string {
		if parent[id] != id {
			parent[id] = find(parent[id])
		}
		return parent[id]
	}
	for _, p := range rows {
		for _, dep := range p.Dependencies {
			if _, ok := index[dep.UUID]; ok && rows[index[dep.UUID]].Scope == p.Scope {
				a, b := find(p.UUID), find(dep.UUID)
				if a < b {
					parent[b] = a
				} else {
					parent[a] = b
				}
			}
		}
	}
	names := map[string]string{}
	types := map[string]PackType{}
	for _, p := range rows {
		id := find(p.UUID)
		if names[id] == "" || (p.Type == Behavior && (types[id] != Behavior || strings.ToLower(p.Name) < strings.ToLower(names[id]))) {
			names[id] = p.Name
			types[id] = p.Type
		}
	}

	for i := range rows {
		rows[i].GroupID = find(rows[i].UUID)
		rows[i].GroupName = names[rows[i].GroupID]
	}
}
