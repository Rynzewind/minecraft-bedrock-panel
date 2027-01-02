package main

import (
	"bytes"
	"image/png"
	"os"
	"testing"
)

func TestWorldListIcons(t *testing.T) {
	seen := map[string]bool{}
	for id, want := range map[string]string{"test": "flask", "creative": "grass", "survival": "pickaxe"} {
		name := serverIcon(id)
		if name != want {
			t.Fatal(id, name)
		}
		var buf bytes.Buffer
		if err := png.Encode(&buf, minecraftIcon(name)); err != nil {
			t.Fatal(err)
		}
		if seen[buf.String()] {
			t.Fatal("duplicate artwork")
		}
		seen[buf.String()] = true
		if id == "test" && os.Getenv("NN_ICON_PREVIEW") != "" {
			if err := os.WriteFile(os.Getenv("NN_ICON_PREVIEW"), buf.Bytes(), 0600); err != nil {
				t.Fatal(err)
			}
		}
	}
}
