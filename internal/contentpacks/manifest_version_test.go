package contentpacks

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestManifestVersionRepresentations(t *testing.T) {
	for _, value := range []string{`[1,0,14]`, `"1.0.14"`} {
		b := []byte(fmt.Sprintf(`{"header":{"name":"Prizma","uuid":"742f24fb-d133-44de-bcab-723a12e23e00","version":%s,"min_engine_version":"1.26.0"},"modules":[{"type":"resources","version":"1.0.14"}]}`, value))
		p, err := parseManifest(b, "")
		if err != nil || p.Version != [3]int{1, 0, 14} || p.MinEngineVersion != [3]int{1, 26, 0} {
			t.Fatalf("%s: pack=%+v error=%v", value, p, err)
		}
	}
}

func TestManifestRejectsInvalidVersions(t *testing.T) {
	for _, value := range []string{`"1.2"`, `"1.2.3.4"`, `"1.-2.3"`, `"1.2.beta"`, `"1.2.3-beta"`, `"1.2.3+build"`, `"1. 2.3"`, `"1.+2.3"`, `"9999999999999999999999999.0.0"`, `[1,2]`, `[1,2,3,4]`, `[1,-2,3]`, `[1,2.5,3]`, `[1,null,3]`, `null`, `{}`} {
		for _, field := range []string{"version", "min_engine_version"} {
			b := []byte(fmt.Sprintf(`{"header":{"name":"Invalid","uuid":"742f24fb-d133-44de-bcab-723a12e23e00",%q:%s},"modules":[{"type":"resources"}]}`, field, value))
			if _, err := parseManifest(b, ""); err == nil {
				t.Errorf("accepted %s=%s", field, value)
			}
		}
	}
}

func TestStringVersionArchivePreservesManifest(t *testing.T) {
	manifest := `{"header":{"name":"Prizma","uuid":"742f24fb-d133-44de-bcab-723a12e23e00","version":"1.0.14","min_engine_version":"1.26.0"},"modules":[{"type":"resources","version":"1.0.14"}]}`
	archive := zipFile(t, map[string]string{"manifest.json": manifest})
	inspected, err := Inspect(archive, DefaultLimits)
	if err != nil || len(inspected.Packs) != 1 {
		t.Fatalf("inspect: %v", err)
	}
	destination := filepath.Join(t.TempDir(), "pack")
	if err := extractPackBytes(inspected.Packs[0].ArchiveData, inspected.Packs[0].Root, destination, DefaultLimits); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(filepath.Join(destination, "manifest.json"))
	if err != nil || !bytes.Equal(actual, []byte(manifest)) {
		t.Fatalf("manifest changed: %v", err)
	}
}
