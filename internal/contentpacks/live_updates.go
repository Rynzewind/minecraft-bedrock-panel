package contentpacks

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

func (m *Manager) liveAssignmentsLocked(id string) (map[string]bool, map[string][3]int) {
	s := m.servers[id]
	if s.Process == nil {
		return m.state.Enabled[id], m.state.EnabledVersions[id]
	}
	enabled := map[string]bool{}
	versions := map[string][3]int{}
	w := m.scanWorld(s)
	if w.fatal {
		return enabled, versions
	}
	for _, as := range w.active {
		for _, a := range as {
			enabled[a.PackID] = true
			versions[a.PackID] = a.Version
		}
	}
	return enabled, versions
}
func (m *Manager) reviewLiveHash(servers []string, packs []Pack) (string, error) {
	var parts []string
	for _, id := range servers {
		w := m.scanWorld(m.servers[id])
		if w.fatal {
			return "", fmt.Errorf("invalid live world configuration")
		}
		b, _ := json.Marshal(w.hashes)
		parts = append(parts, id, string(b))
		for _, p := range packs {
			hash, err := targetFingerprint(w, p.UUID)
			if err != nil {
				return "", err
			}
			parts = append(parts, p.UUID, hash)
		}
	}
	sort.Strings(parts)
	return digest([]byte(strings.Join(parts, "\x00"))), nil
}
