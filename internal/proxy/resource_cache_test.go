package proxy

import (
	"nethernet-multi-server/internal/config"
	"os"
	"path/filepath"
	"testing"
)

func TestPreparedPacksReuseArchivesAndDetectContentChangesWithSameTimestamp(t *testing.T) {
	root := t.TempDir()
	t.Setenv("APPDATA", root)
	world := filepath.Join(root, "worlds", "test")
	id := "4b8f1c3e-9d52-4a70-b7e0-6c1f8a3d5b92"
	pack := filepath.Join(root, "resource_packs", id)
	os.MkdirAll(world, 0700)
	os.MkdirAll(pack, 0700)
	manifest := `{"format_version":2,"header":{"name":"Test","description":"test","uuid":"` + id + `","version":[1,0,0],"min_engine_version":[1,21,0]},"modules":[{"type":"resources","uuid":"1a7c9e5f-3b24-4d80-90f2-7e5c1b8a4d60","version":[1,0,0]}]}`
	os.WriteFile(filepath.Join(pack, "manifest.json"), []byte(manifest), 0600)
	activation := filepath.Join(world, "world_resource_packs.json")
	os.WriteFile(activation, []byte(`[{"pack_id":"`+id+`","version":[1,0,0]}]`), 0600)
	asset := filepath.Join(pack, "asset.txt")
	os.WriteFile(asset, []byte("AAAA"), 0600)
	info, _ := os.Stat(asset)
	server := config.Server{Process: &config.Process{WorkingDirectory: root, WorldDirectory: world}}
	first, err := activeResourcePacks(server)
	if err != nil || len(first) != 1 {
		t.Fatalf("prepare: %v", err)
	}
	second, err := activeResourcePacks(server)
	if err != nil || second[0] != first[0] {
		t.Fatal("unchanged packs were recompiled")
	}
	os.WriteFile(asset, []byte("BBBB"), 0600)
	os.Chtimes(asset, info.ModTime(), info.ModTime())
	changed, err := activeResourcePacks(server)
	if err != nil || changed[0].Checksum() == first[0].Checksum() {
		t.Fatal("modified asset was served from stale cache")
	}
	os.WriteFile(activation, []byte(`[{"pack_id":"`+id+`","version":[1,0,1]}]`), 0600)
	if _, err := activeResourcePacks(server); err == nil {
		t.Fatal("cache bypassed activation/manifest version validation")
	}
}
