package contentpacks

import (
	"encoding/json"
	"fmt"
	"nethernet-multi-server/internal/config"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestStartupEvidenceIsQualifiedAndUnusualFolderNamesStillDiscover(t *testing.T) {
	_, m := reconcileFixture(t)
	s := m.servers["creative"]
	v := [3]int{1, 0, 0}
	liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "vanilla_custom_addon"), auditBP, "A real custom addon", v, Behavior, nil)
	writeSelection(t, s.Process.WorldDirectory, Behavior, activation{auditBP, v})
	os.MkdirAll(s.Process.LogDirectory, 0700)
	stamp := time.Date(2027, 1, 1, 12, 0, 0, 0, time.Local)
	os.WriteFile(filepath.Join(s.Process.LogDirectory, "20270101-120000-bedrock.log"), []byte("Pack Stack - [00] A real custom addon (id: "+auditBP+", version: 1.0.0) @ behavior_packs/vanilla_custom_addon"), 0600)
	m.SetRuntimeReader(func(string) RuntimeState { return RuntimeState{Running: true, Started: stamp} })
	a := findLive(t, m.InventoryState(), auditBP).Servers["creative"]
	if a.Status != "loaded" || a.Evidence == nil || !a.Evidence.Current {
		t.Fatal("current startup evidence missing", a)
	}
	m.SetRuntimeReader(func(string) RuntimeState { return RuntimeState{Running: true, Started: stamp.Add(time.Hour)} })
	a = findLive(t, m.InventoryState(), auditBP).Servers["creative"]
	if a.Status == "loaded" || a.Evidence.Current {
		t.Fatal("stale log presented as current")
	}
}

func TestUnreviewedLegacyPendingAndMalformedJSONNeverApply(t *testing.T) {
	root, m := reconcileFixture(t)
	s := m.servers["creative"]
	p := liveFixturePack(t, filepath.Join(root, "library"), auditBP, "Requested", [3]int{1, 0, 0}, Behavior, nil)
	m.state.Packs = []StoredPack{p}
	m.state.Pending = []Operation{{ServerID: "creative", PackUUID: auditBP, Version: p.Version, Enable: true, Pinned: true}}
	if err := m.Apply("creative"); err == nil {
		t.Fatal("legacy unreviewed pending operation applied")
	}
	m.CancelPending("creative")
	os.MkdirAll(s.Process.WorldDirectory, 0700)
	file := filepath.Join(s.Process.WorldDirectory, activationName(Behavior))
	os.WriteFile(file, []byte("{broken"), 0600)
	if err := m.Stage("creative", auditBP, true); err == nil {
		t.Fatal("staged against malformed JSON")
	}
	b, _ := os.ReadFile(file)
	if string(b) != "{broken" {
		t.Fatal("invalid world file rewritten")
	}
}

func TestReviewedUpdateRejectsExternalScriptEditDuringReview(t *testing.T) {
	m, servers := versionFixture(t)
	review, err := m.PreviewUpdate(versionArchive(t, 2), updatePackID, []string{"creative"}, map[string][3]int{"creative": {1, 26, 60}})
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(servers[0].Process.WorkingDirectory, "behavior_packs", updatePackID, "externally-edited.js")
	os.WriteFile(path, []byte("keep latest edit"), 0600)
	if err = m.StageUpdate(review.ID); err == nil {
		t.Fatal("stale review accepted after external edit")
	}
}

func TestStalePinCannotActivateRetainedOlderFolder(t *testing.T) {
	root, m := reconcileFixture(t)
	s := m.servers["creative"]
	old := liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "old-retained"), auditBP, "Older", [3]int{1, 0, 1}, Behavior, nil)
	newer := liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "active-newer"), auditBP, "Newer", [3]int{1, 1, 3}, Behavior, nil)
	m.state.Packs = []StoredPack{liveFixturePack(t, filepath.Join(root, "library"), auditBP, "Stale library", old.Version, Behavior, nil)}
	writeSelection(t, s.Process.WorldDirectory, Behavior, activation{auditBP, newer.Version})
	if err := m.Stage("creative", auditBP, true); err != nil {
		t.Fatal(err)
	}
	// Simulate a damaged/stale saved pin with otherwise current conflict metadata.
	m.state.Pending[0].Version = old.Version
	if err := m.Apply("creative"); err == nil {
		t.Fatal("activated older retained folder")
	}
}

const auditBP = "152b5254-53ab-4dce-87bb-11bbe402af01"
const auditRP = "152b5254-53ab-4dce-87bb-11bbe402af02"
const auditOther = "152b5254-53ab-4dce-87bb-11bbe402af03"

func liveFixturePack(t *testing.T, root, id, name string, v [3]int, typ PackType, deps []Dependency) StoredPack {
	t.Helper()
	os.MkdirAll(root, 0700)
	module := "resources"
	if typ == Behavior {
		module = "data"
	}
	data := map[string]any{"format_version": 2, "header": map[string]any{"uuid": id, "name": name, "description": "Fixture", "version": v}, "modules": []any{map[string]any{"type": module, "uuid": "152b5254-53ab-4dce-87bb-11bbe402afff", "version": v}}, "dependencies": deps}
	b, _ := json.Marshal(data)
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
	return StoredPack{Pack: Pack{UUID: id, Name: name, Type: typ, Version: v, Dependencies: deps}, InstalledPath: root}
}
func writeSelection(t *testing.T, world string, typ PackType, entries ...activation) {
	t.Helper()
	os.MkdirAll(world, 0700)
	b, _ := json.Marshal(entries)
	if err := os.WriteFile(filepath.Join(world, "world_"+string(typ)+"_packs.json"), b, 0600); err != nil {
		t.Fatal(err)
	}
}
func findLive(t *testing.T, rows []InventoryItem, id string) InventoryItem {
	t.Helper()
	for _, r := range rows {
		if r.UUID == id {
			return r
		}
	}
	t.Fatal("missing inventory UUID", id)
	return InventoryItem{}
}

func TestReconcileDiscoversUUIDInArbitraryFolderAndIndependentWorldVersions(t *testing.T) {
	root, m := reconcileFixture(t)
	for _, id := range []string{"creative", "survival"} {
		s := m.servers[id]
		v := [3]int{1, 1, 3}
		if id == "creative" {
			v = [3]int{1, 0, 1}
		}
		liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "custom-folder"), auditBP, "External BP", v, Behavior, []Dependency{{UUID: auditRP, Version: [3]int{2, 0, 0}}})
		liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "resource_packs", "different-folder"), auditRP, "External RP", [3]int{2, 0, 0}, Resource, nil)
		writeSelection(t, s.Process.WorldDirectory, Behavior, activation{auditBP, v})
		writeSelection(t, s.Process.WorldDirectory, Resource, activation{auditRP, [3]int{2, 0, 0}})
	}
	// Shared stale catalogue must not win over either world's actual version.
	old := liveFixturePack(t, filepath.Join(root, "library"), auditBP, "Old BP", [3]int{1, 0, 1}, Behavior, nil)
	m.state.Packs = []StoredPack{old}
	rows := m.InventoryState()
	bp := findLive(t, rows, auditBP)
	rp := findLive(t, rows, auditRP)
	if bp.Servers["survival"].Version != [3]int{1, 1, 3} || bp.Servers["creative"].Version != [3]int{1, 0, 1} || !rp.Servers["survival"].Enabled {
		t.Fatal("live assignments not authoritative", bp.Servers, rp.Servers)
	}
	if !bp.Servers["survival"].External || bp.GroupID != rp.GroupID {
		t.Fatal("external origin or BP/RP grouping missing")
	}
	if rp.Servers["survival"].InstalledVersions[0] != [3]int{2, 0, 0} {
		t.Fatal("independent RP version lost")
	}
	// Direct deployment after the initial scan must be visible without restarting.
	liveFixturePack(t, filepath.Join(m.servers["survival"].Process.WorkingDirectory, "resource_packs", "another"), auditOther, "Newly deployed", [3]int{4, 0, 0}, Resource, nil)
	if findLive(t, m.InventoryState(), auditOther).Servers["survival"].Status != "disabled" {
		t.Fatal("external change not detected")
	}
}

func TestReconcileReportsMissingMismatchAndMalformedActivationWithoutWriting(t *testing.T) {
	_, m := reconcileFixture(t)
	s := m.servers["creative"]
	liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "named"), auditBP, "Mismatch", [3]int{2, 0, 0}, Behavior, nil)
	writeSelection(t, s.Process.WorldDirectory, Behavior, activation{auditBP, [3]int{1, 0, 0}}, activation{auditOther, [3]int{1, 0, 0}})
	rows := m.InventoryState()
	if findLive(t, rows, auditBP).Servers["creative"].Status != "version-mismatched" || findLive(t, rows, auditOther).Servers["creative"].Status != "missing" {
		t.Fatal("discrepancy hidden")
	}
	p := filepath.Join(s.Process.WorldDirectory, "world_resource_packs.json")
	os.WriteFile(p, []byte("{broken"), 0600)
	report := m.Reconcile()
	if len(report.Issues) == 0 {
		t.Fatal("invalid JSON hidden")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "{broken" {
		t.Fatal("read-only reconciliation rewrote configuration")
	}
}

func TestApplyUnrelatedChangeNeverReplaysStaleAssignmentsOrOrder(t *testing.T) {
	root, m := reconcileFixture(t)
	s := m.servers["creative"]
	world := s.Process.WorldDirectory
	external := liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "developer-folder"), auditBP, "Newer external", [3]int{1, 1, 3}, Behavior, nil)
	stale := liveFixturePack(t, filepath.Join(root, "library", "old"), auditBP, "Stale", [3]int{1, 0, 1}, Behavior, nil)
	next := liveFixturePack(t, filepath.Join(root, "library", "new"), auditOther, "Requested", [3]int{1, 0, 0}, Behavior, nil)
	m.state.Packs = []StoredPack{stale, next}
	m.state.Enabled["creative"] = map[string]bool{auditBP: false}
	writeSelection(t, world, Behavior, activation{auditBP, external.Version})
	os.WriteFile(filepath.Join(external.InstalledPath, "custom.js"), []byte("keep custom"), 0600)
	if err := m.Stage("creative", auditOther, true); err != nil {
		t.Fatal(err)
	}
	// An unrelated external deployment after staging must merge, not disappear.
	liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "resource_packs", "independent"), auditRP, "Independent", [3]int{3, 0, 0}, Resource, nil)
	writeSelection(t, world, Resource, activation{auditRP, [3]int{3, 0, 0}})
	if err := m.Apply("creative"); err != nil {
		t.Fatal(err)
	}
	var got []activation
	b, _ := os.ReadFile(filepath.Join(world, "world_behavior_packs.json"))
	json.Unmarshal(b, &got)
	if len(got) != 2 || got[0].PackID != auditBP || got[0].Version != external.Version || got[1].PackID != auditOther {
		t.Fatalf("stale replay/order loss: %s", b)
	}
	b, err := os.ReadFile(filepath.Join(external.InstalledPath, "custom.js"))
	if err != nil || string(b) != "keep custom" {
		t.Fatal("external files changed", err)
	}
	b, _ = os.ReadFile(filepath.Join(world, "world_resource_packs.json"))
	if string(b) != fmt.Sprintf(`[{"pack_id":%q,"version":[3,0,0]}]`, auditRP) {
		t.Fatal("untouched RP configuration rewritten", string(b))
	}
}

func TestApplyRejectsTargetChangedAfterStageAndPreservesDisabledFiles(t *testing.T) {
	_, m := reconcileFixture(t)
	s := m.servers["creative"]
	p := liveFixturePack(t, filepath.Join(s.Process.WorkingDirectory, "behavior_packs", "custom"), auditBP, "External", [3]int{1, 1, 3}, Behavior, nil)
	writeSelection(t, s.Process.WorldDirectory, Behavior, activation{auditBP, p.Version})
	if err := m.Stage("creative", auditBP, false); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(filepath.Join(p.InstalledPath, "external-edit.js"), []byte("new edit"), 0600)
	if err := m.Apply("creative"); err == nil {
		t.Fatal("conflicting external edit was overwritten")
	}
	if err := m.CancelPending("creative"); err != nil {
		t.Fatal(err)
	}
	if err := m.Stage("creative", auditBP, false); err != nil {
		t.Fatal(err)
	}
	if err := m.Apply("creative"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(p.InstalledPath, "external-edit.js")); err != nil {
		t.Fatal("disable deleted pack files")
	}
	if findLive(t, m.InventoryState(), auditBP).Servers["creative"].Enabled {
		t.Fatal("explicit disable not applied")
	}
}

func reconcileFixture(t *testing.T) (string, *Manager) {
	t.Helper()
	root := t.TempDir()
	var servers []config.Server
	for _, id := range []string{"creative", "survival"} {
		base := filepath.Join(root, id)
		os.MkdirAll(base, 0700)
		servers = append(servers, config.Server{ID: id, Name: id, Process: &config.Process{WorkingDirectory: base, WorldDirectory: filepath.Join(base, "world"), LogDirectory: filepath.Join(base, "logs")}})
	}
	m, err := NewManager(filepath.Join(root, "staging"), servers)
	if err != nil {
		t.Fatal(err)
	}
	return root, m
}
