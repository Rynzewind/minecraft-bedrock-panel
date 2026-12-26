package migration

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestLargeFileInventoryManifest(t *testing.T) {
	files := make([]FileEntry, 100421)
	for i := range files {
		files[i] = FileEntry{Path: fmt.Sprintf("Test/resource_packs/462342aa-57a9-4d69-b843-b83eb03db81a/%sasset-%06d.json", strings.Repeat("nested-assets/", 5), i), Size: 128, SHA256: strings.Repeat("0", 64)}
	}
	m := Manifest{FormatVersion: FormatVersion, SourceRoot: t.TempDir(), Files: files}
	pretty, _ := json.MarshalIndent(m, "", "  ")
	if len(pretty) <= 16<<20 {
		t.Fatal("fixture does not reproduce old budget")
	}
	data, err := encodeManifest(m)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) >= len(pretty) {
		t.Fatal("manifest was not compacted")
	}
	var got Manifest
	if err = json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != len(files) || got.Files[100420] != files[100420] {
		t.Fatal("inventory entries changed")
	}
	if err = preflightInventoryManifest(files, m.SourceRoot); err != nil {
		t.Fatal(err)
	}
}
func TestManifestBudgetRejectsBeforeArchiveCreation(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(t.TempDir(), "snapshot.zip")
	m := Manifest{Files: make([]FileEntry, maxFiles+1)}
	if err := WriteArchive(context.Background(), root, out, m); err == nil || !strings.Contains(err.Error(), "too many") {
		t.Fatal("budget was not checked before payload access", err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("invalid manifest created an archive", err)
	}
	if err := preflightInventoryManifest(make([]FileEntry, maxFiles), root); err == nil {
		t.Fatal("no room reserved for portable account metadata")
	}
}
func TestLargeManifestArchiveAndWindowsReader(t *testing.T) {
	root := t.TempDir()
	put(t, root, "payload.dat", "verified recovery data")
	f, err := fileEntry(root, filepath.Join(root, "payload.dat"))
	if err != nil {
		t.Fatal(err)
	}
	m := Manifest{FormatVersion: FormatVersion, SourceRoot: root, Files: []FileEntry{f}, Components: []Component{{Name: strings.Repeat("x", 16<<20), Version: "fixture"}}}
	out := filepath.Join(t.TempDir(), "large-metadata.zip")
	if err = WriteArchive(context.Background(), root, out, m); err != nil {
		t.Fatal(err)
	}
	got, err := VerifyArchive(context.Background(), out)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != 1 || got.Files[0] != f {
		t.Fatal("payload metadata changed")
	}
	z, err := zip.OpenReader(out)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, entry := range z.File {
		if entry.Name == "manifest.json" {
			found = entry.UncompressedSize64 > 16<<20
		}
	}
	z.Close()
	if !found {
		t.Fatal("fixture did not exceed legacy cap")
	}
	if runtime.GOOS == "windows" {
		ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
		defer cancel()
		harness, err := filepath.Abs(filepath.Join("..", "..", "scripts", "tests", "large-manifest-harness.ps1"))
		if err != nil {
			t.Fatal(err)
		}
		shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		output, err := exec.CommandContext(ctx, shell, "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", harness, "-ArchivePath", out).CombinedOutput()
		if err != nil {
			t.Fatalf("Windows restore reader: %v: %s", err, output)
		}
	}
}
func TestArchiveReaderKeepsManifestUpperBound(t *testing.T) {
	z := &zip.Reader{File: []*zip.File{{FileHeader: zip.FileHeader{Name: "manifest.json", UncompressedSize64: uint64(maxManifest) + 1}}}}
	if _, err := verifyZip(context.Background(), z); err == nil || !strings.Contains(err.Error(), "oversized") {
		t.Fatal("oversized manifest accepted", err)
	}
}
