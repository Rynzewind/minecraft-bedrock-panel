package migration

import "strings"

// IncludeAddons controls the optional complete library and original downloads.
// Server-installed packs and world pack selections always travel with worlds.
type SnapshotOptions struct {
	IncludeAddons bool
	Kind          string
	EmptyOnly     bool
}

func filterAddonLibrary(files []FileEntry, include bool) []FileEntry {
	if include {
		return files
	}
	result := make([]FileEntry, 0, len(files))
	for _, f := range files {
		name := strings.ToLower(f.Path)
		if strings.HasPrefix(name, "addons/") || strings.HasPrefix(name, "multiserver/content-staging/") {
			continue
		}
		result = append(result, f)
	}
	return result
}
func BuildInventoryWithOptions(root, output string, options SnapshotOptions) ([]FileEntry, error) {
	scope, err := loadSnapshotScope(root, options)
	if err != nil {
		return nil, err
	}
	files, err := buildInventory(root, output, true, scope)
	return filterAddonLibrary(files, options.IncludeAddons), err
}
func inventoryForSnapshotSizing(root, output string, include bool, scope snapshotScope) ([]FileEntry, error) {
	files, err := buildInventory(root, output, false, scope)
	return filterAddonLibrary(files, include), err
}
