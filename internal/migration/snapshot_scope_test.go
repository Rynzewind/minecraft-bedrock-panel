package migration

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/online"
	"nethernet-multi-server/internal/supervisor"
)

func TestScheduledSnapshotOmitsDisabledWorldButManualKeepsIt(t *testing.T) {
	root := fixture(t)
	configPath := filepath.Join(root, "MultiServer", "config.json")
	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatal(err)
	}
	test := cfg.Servers[0]
	test.ID, test.Name, test.NetworkID, test.Backend = "test", "Test", "13468123138000001938", "192.168.1.239:19138"
	test.Disabled = true
	p := *test.Process
	p.WorkingDirectory = filepath.Join(root, "Test")
	p.Executable = filepath.Join(p.WorkingDirectory, "bedrock_server.exe")
	p.WorldDirectory = filepath.Join(p.WorkingDirectory, "worlds", "World")
	p.LogDirectory = filepath.Join(p.WorkingDirectory, "logs")
	test.Process = &p
	cfg.Servers = append(cfg.Servers, test)
	data, _ := json.Marshal(cfg)
	put(t, root, "MultiServer/config.json", string(data))
	put(t, root, "Test/bedrock_server.exe", "fixture")
	put(t, root, "Test/worlds/World/db/CURRENT", "disabled-world-sentinel")
	put(t, root, "MultiServer/identities/"+test.NetworkID+".pem", "disabled-identity-sentinel")
	put(t, root, "MultiServer/online/settings.json", `{"version":1,"settings":{"version":1,"servers":{"creative":{},"test":{}}},"players":[]}`)
	put(t, root, "MultiServer/installation-resources.json", `{"network":{"servers":[{"id":"creative"},{"id":"test"}]},"aliases":[{"ip":"192.168.1.239"}]}`)
	s := &fakeSupervisor{states: []supervisor.Status{{ID: "creative", State: supervisor.Stopped}, {ID: "test", Disabled: true, State: supervisor.Stopped}}}
	m := NewManager(root, s, emptyExport)
	jobID, err := m.StartWithOptions(context.Background(), filepath.Join(t.TempDir(), "Scheduled", "2026-12-10_01-00-00"), SnapshotOptions{Kind: "scheduled", IncludeAddons: true})
	if err != nil {
		t.Fatal(err)
	}
	job := waitJob(t, m, jobID)
	if job.Error != "" || !job.Validated {
		t.Fatalf("snapshot failed: %+v", job)
	}
	manifest, err := VerifyArchive(context.Background(), job.Path)
	if err != nil {
		t.Fatal(err)
	}
	if manifest.Backup == nil || strings.Join(manifest.Backup.OmittedWorlds, ",") != "test" {
		t.Fatal("omitted world not recorded")
	}
	for _, f := range manifest.Files {
		if strings.HasPrefix(f.Path, "Test/") || strings.Contains(f.Path, test.NetworkID) {
			t.Fatal("disabled files archived", f.Path)
		}
	}
	dst := filepath.Join(t.TempDir(), "restored")
	if _, err = Restore(context.Background(), RestoreOptions{ArchivePath: job.Path, Destination: dst, LANAddress: "10.42.8.9", BroadcastAddress: "10.42.8.255"}); err != nil {
		t.Fatal(err)
	}
	restored, err := config.Load(filepath.Join(dst, "MultiServer", "config.json"))
	if err != nil || len(restored.Servers) != 1 || restored.Servers[0].ID != "creative" {
		t.Fatal("restored world selection", restored, err)
	}
	if _, err = online.New(filepath.Join(dst, "MultiServer", "online", "settings.json"), restored.Servers); err != nil {
		t.Fatal(err)
	}
	if b, err := os.ReadFile(configPath); err != nil || string(b) != string(data) {
		t.Fatal("live fixture config changed", err)
	}
	files, err := BuildInventoryWithOptions(root, t.TempDir(), SnapshotOptions{Kind: "manual", IncludeAddons: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if f.Path == "Test/worlds/World/db/CURRENT" {
			return
		}
	}
	t.Fatal("manual archive omitted disabled world")
}
