package migration

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"

	"nethernet-multi-server/internal/config"
)

type snapshotScope struct {
	ids, paths, addresses map[string]bool
	omitted               []string
}

func loadSnapshotScope(root string, options SnapshotOptions) (snapshotScope, error) {
	var scope snapshotScope
	if options.Kind != "scheduled" {
		return scope, nil
	}
	cfg, err := config.Load(filepath.Join(root, "MultiServer", "config.json"))
	if err != nil {
		return scope, err
	}
	scope.ids = map[string]bool{}
	scope.paths = map[string]bool{}
	scope.addresses = map[string]bool{}
	for _, s := range cfg.Servers {
		if !s.Disabled {
			continue
		}
		id := s.EffectiveID()
		scope.ids[id] = true
		scope.omitted = append(scope.omitted, id)
		scope.paths[strings.ToLower("MultiServer/identities/"+s.NetworkID+".pem")] = true
		ip, _, _ := net.SplitHostPort(s.Backend)
		if ip != "" && ip != cfg.InterfaceIP {
			scope.addresses[ip] = true
		}
	}
	if len(scope.omitted) == len(cfg.Servers) {
		return scope, errors.New("scheduled backup skipped because all worlds are disabled")
	}
	for _, s := range cfg.Servers {
		if !s.Disabled {
			ip, _, _ := net.SplitHostPort(s.Backend)
			delete(scope.addresses, ip)
		}
	}
	return scope, nil
}

func (s snapshotScope) pruneMap(value any) {
	if fields, ok := value.(map[string]any); ok {
		for id := range s.ids {
			delete(fields, id)
		}
	}
}
func pruneRows(value any, omit func(map[string]any) bool) any {
	rows, ok := value.([]any)
	if !ok {
		return value
	}
	kept := make([]any, 0, len(rows))
	for _, row := range rows {
		fields, _ := row.(map[string]any)
		if !omit(fields) {
			kept = append(kept, row)
		}
	}
	return kept
}
func (s snapshotScope) omitWorld(row map[string]any) bool {
	id, _ := row["id"].(string)
	if id == "" {
		id, _ = row["name"].(string)
	}
	return s.ids[id]
}

func (s snapshotScope) rewriteMetadata(stage string, files []FileEntry) error {
	if len(s.omitted) == 0 {
		return nil
	}
	for i, f := range files {
		switch strings.ToLower(f.Path) {
		case "multiserver/config.json", "multiserver/online/settings.json", "multiserver/installation-resources.json", "multiserver/content-staging/state.json", "multiserver/server-settings/state.json":
		default:
			continue
		}
		path := filepath.Join(stage, filepath.FromSlash(f.Path))
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var doc map[string]any
		decoder := json.NewDecoder(strings.NewReader(string(data)))
		decoder.UseNumber()
		if err = decoder.Decode(&doc); err != nil {
			return fmt.Errorf("rewrite %s: %w", f.Path, err)
		}
		if doc == nil {
			return fmt.Errorf("missing metadata in %s", f.Path)
		}
		switch strings.ToLower(f.Path) {
		case "multiserver/config.json":
			doc["servers"] = pruneRows(doc["servers"], s.omitWorld)
		case "multiserver/online/settings.json":
			if settings, ok := doc["settings"].(map[string]any); ok {
				s.pruneMap(settings["servers"])
			}
			if players, ok := doc["players"].([]any); ok {
				for _, player := range players {
					if fields, ok := player.(map[string]any); ok {
						s.pruneMap(fields["permissions"])
					}
				}
			}
		case "multiserver/installation-resources.json":
			if network, ok := doc["network"].(map[string]any); ok {
				network["servers"] = pruneRows(network["servers"], s.omitWorld)
			}
			if aliases, ok := doc["aliases"].([]any); ok {
				kept := make([]any, 0, len(aliases))
				for _, alias := range aliases {
					ip, _ := alias.(string)
					if fields, ok := alias.(map[string]any); ok {
						ip, _ = fields["ip"].(string)
						if ip == "" {
							ip, _ = fields["ip_address"].(string)
						}
					}
					if !s.addresses[ip] {
						kept = append(kept, alias)
					}
				}
				doc["aliases"] = kept
			}
		case "multiserver/content-staging/state.json":
			for _, key := range []string{"enabled", "enabled_versions", "pending_resource_policy"} {
				s.pruneMap(doc[key])
			}
			doc["pending"] = pruneRows(doc["pending"], func(row map[string]any) bool { id, _ := row["ServerID"].(string); return s.ids[id] })
		case "multiserver/server-settings/state.json":
			s.pruneMap(doc["pending"])
		}
		data, err = json.MarshalIndent(doc, "", "  ")
		if err != nil {
			return err
		}
		if err = os.WriteFile(path, append(data, '\n'), 0600); err != nil {
			return err
		}
		files[i], err = fileEntry(stage, path)
		if err != nil {
			return err
		}
	}
	return nil
}
