package serverupdate

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestContentBackupKeepsActiveLibraryWithoutDuplicatingHistory(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "library")
	dst := filepath.Join(root, "snapshot")
	files := map[string]string{"state.json": "state", "packs/active/manifest.json": "current", "update-reviews/candidate.mcaddon": "review", "backups/old/world.db": "history", "uninstall-backups/old/pack.json": "uninstalled"}
	for name, data := range files {
		p := filepath.Join(src, name)
		os.MkdirAll(filepath.Dir(p), 0700)
		if err := os.WriteFile(p, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := copyCurrentContentLibrary(src, dst); err != nil {
		t.Fatal(err)
	}
	for name, data := range files {
		b, err := os.ReadFile(filepath.Join(src, name))
		if err != nil || string(b) != data {
			t.Fatal("original library/history changed", name)
		}
	}
	for _, name := range []string{"state.json"} {
		if _, err := os.Stat(filepath.Join(dst, name)); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"backups", "uninstall-backups", "packs", "update-reviews"} {
		if _, err := os.Stat(filepath.Join(dst, name)); !os.IsNotExist(err) {
			t.Fatal("history duplicated", name)
		}
	}
}

func TestInterruptedServerSnapshotIsReusedOnlyWhenCompleteAndUnchanged(t *testing.T) {
	for _, change := range []string{"unchanged", "changed-live", "missing-snapshot-file", "extra-snapshot-file", "changed-config", "changed-archive", "changed-version"} {
		t.Run(change, func(t *testing.T) {
			m, _, live := fixture(t)
			prior := filepath.Join(m.root, "MultiServer", "backups", "server-updates", "prior")
			snapshot := filepath.Join(prior, "servers", "creative")
			if err := copyTree(live, snapshot); err != nil {
				t.Fatal(err)
			}
			if err := copyVerified(m.path, filepath.Join(prior, "config.json")); err != nil {
				t.Fatal(err)
			}
			oldBytes, err := os.ReadFile(filepath.Join(snapshot, "bedrock_server.exe"))
			if err != nil {
				t.Fatal(err)
			}
			hash := sha256.Sum256([]byte("official archive"))
			r := Release{Version: "1.26.70.3"}
			m.resume = &Status{Backup: prior, Version: r.Version, SHA256: hex.EncodeToString(hash[:])}
			switch change {
			case "changed-live":
				os.WriteFile(filepath.Join(live, "bedrock_server.exe"), []byte("new bytes"), 0600)
			case "missing-snapshot-file":
				os.Remove(filepath.Join(snapshot, "bedrock_server.exe"))
			case "extra-snapshot-file":
				os.WriteFile(filepath.Join(snapshot, "extra"), []byte("extra"), 0600)
			case "changed-config":
				os.WriteFile(filepath.Join(prior, "config.json"), []byte("different config"), 0600)
			case "changed-archive":
				m.resume.SHA256 = "different"
			case "changed-version":
				m.resume.Version = "1.26.60.6"
			}
			target := filepath.Join(m.root, "MultiServer", "backups", "server-updates", "next", "servers", "creative")
			reused := m.reuseServerBackup(r, hash, "creative", live, target)
			if reused != (change == "unchanged") {
				t.Fatalf("reuse=%v", reused)
			}
			if reused {
				newBytes, err := os.ReadFile(filepath.Join(target, "bedrock_server.exe"))
				if err != nil || !bytes.Equal(oldBytes, newBytes) {
					t.Fatal("verified snapshot was recopied or lost")
				}
			}
			if !reused {
				if _, err := os.Stat(snapshot); err != nil {
					t.Fatal("rejected snapshot was changed")
				}
			}
		})
	}
}

func TestInterruptedBackupCandidateSurvivesHelperRestart(t *testing.T) {
	m, s, _ := fixture(t)
	m.status = Status{Phase: "backup", Backup: filepath.Join(m.root, "MultiServer", "backups", "server-updates", "prior"), Version: "1.26.70.3", SHA256: "archive"}
	if err := m.save(); err != nil {
		t.Fatal(err)
	}
	first := New(m.root, m.path, s)
	if first.resume == nil || first.Status().Recovery {
		t.Fatal("read-only backup was not resumable")
	}
	second := New(m.root, m.path, s)
	if second.resume == nil || second.Status().Recovery {
		t.Fatal("second helper restart lost resumable snapshot")
	}

}
