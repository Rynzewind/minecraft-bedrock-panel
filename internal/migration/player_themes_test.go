package migration

import "testing"

func TestPlayerThemesAndArchiveTravelWithSnapshot(t *testing.T) {
	root := fixture(t)
	put(t, root, "MultiServer/player-themes/settings.json", `{"version":1,"worlds":{"test":{"101":{"xuid":"101","gamertag":"Player","dark":true}}},"migrated":{"test":true}}`)
	put(t, root, "MultiServer/player-themes/DarkModeTheme.mcpack", "theme fixture")
	files, err := BuildInventoryWithOptions(root, t.TempDir(), SnapshotOptions{IncludeAddons: true})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, f := range files {
		seen[f.Path] = true
	}
	for _, path := range []string{"MultiServer/player-themes/settings.json", "MultiServer/player-themes/DarkModeTheme.mcpack"} {
		if !seen[path] {
			t.Fatal("snapshot lost player themes", path)
		}
	}
}
