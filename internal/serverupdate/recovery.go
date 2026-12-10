package serverupdate

import (
	"context"
	"encoding/json"
	"fmt"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/supervisor"
	"os"
	"path/filepath"
)

// Recover restores the verified pre-update state. The displaced state is retained.
func (m *Manager) Recover(ctx context.Context, ack bool) (Status, error) {
	m.mu.Lock()
	if m.busy || !m.status.Recovery || !ack {
		m.mu.Unlock()
		return Status{}, fmt.Errorf("explicit pre-update backup recovery confirmation is required")
	}
	backup := m.status.Backup
	m.busy = true
	m.mu.Unlock()
	defer func() { m.mu.Lock(); m.busy = false; m.mu.Unlock() }()
	parent := filepath.Join(m.root, "MultiServer", "backups", "server-updates")
	if filepath.Dir(backup) != parent {
		return Status{}, fmt.Errorf("invalid recovery backup")
	}
	if e := noLinks(backup); e != nil {
		return Status{}, e
	}
	if e := verifyBackup(backup); e != nil {
		return Status{}, e
	}
	// Scoped automatic backups keep the complete original config for rollback.
	// Only the verified selection has server trees to restore.
	var scope backupScope
	scopeBytes, err := os.ReadFile(filepath.Join(backup, scopeFile))
	if err == nil {
		if err = json.Unmarshal(scopeBytes, &scope); err != nil {
			return Status{}, err
		}
	} else if !os.IsNotExist(err) {
		return Status{}, err
	}
	skipped := make(map[string]bool, len(scope.SkippedDisabled))
	for _, id := range scope.SkippedDisabled {
		skipped[id] = true
	}
	b, e := os.ReadFile(filepath.Join(backup, "config.json"))
	if e != nil {
		return Status{}, e
	}
	var cfg config.Config
	if e = json.Unmarshal(b, &cfg); e != nil {
		return Status{}, e
	}
	selected := cfg.Servers[:0]
	for _, s := range cfg.Servers {
		s.ID = s.EffectiveID()
		if skipped[s.ID] {
			if !s.Disabled {
				return Status{}, fmt.Errorf("update backup excludes an enabled world: %s", s.ID)
			}
			continue
		}
		selected = append(selected, s)
	}
	if len(selected) == 0 || len(selected)+len(skipped)!=len(cfg.Servers) {
		return Status{}, fmt.Errorf("invalid update backup scope")
	}
	cfg.Servers = selected
	selectedIDs := make(map[string]bool, len(selected))
	for _, s := range selected {
		selectedIDs[s.ID] = true
	}
	for _, s := range m.s.Statuses() {
		if skipped[s.ID] {continue}
		if s.State != supervisor.Stopped && s.State != supervisor.Failed {
			return Status{}, fmt.Errorf("stop %s before recovery",s.ID)
		}
		delete(selectedIDs, s.ID)
	}
	if len(selectedIDs) != 0 {
		return Status{}, fmt.Errorf("cannot verify all selected server states for recovery")
	}
	for _, s := range cfg.Servers {
		if !safeID(s.ID) || s.Process == nil || !within(m.root, s.Process.WorkingDirectory) || filepath.Clean(s.Process.WorkingDirectory) == filepath.Clean(m.root) {
			return Status{}, fmt.Errorf("unsafe recovery server location")
		}
		stage := filepath.Join(backup, "recovery-staging", s.ID)
		if _, e = os.Stat(stage); e == nil {
			return Status{}, fmt.Errorf("existing recovery staging requires manual review")
		}
		if e = copyTree(filepath.Join(backup, "servers", s.ID), stage); e != nil {
			return Status{}, e
		}
	}
	if e = m.phase("recovering", "Restoring verified pre-update backup; displaced current data will be kept."); e != nil {
		return Status{}, e
	}
	for _, s := range cfg.Servers {
		dst := s.Process.WorkingDirectory
		if e = noLinks(dst); e != nil {
			return Status{}, e
		}
		saved := filepath.Join(backup, "displaced", s.ID)
		if e = os.MkdirAll(filepath.Dir(saved), 0700); e != nil {
			return Status{}, e
		}
		if e = os.Rename(dst, saved); e != nil {
			return Status{}, e
		}
		if e = os.Rename(filepath.Join(backup, "recovery-staging", s.ID), dst); e != nil {
			_ = os.Rename(saved, dst)
			return Status{}, e
		}
	}
	if e = atomicWrite(m.path, b); e != nil {
		return Status{}, e
	}
	m.mu.Lock()
	m.status.Recovery = false
	m.status.Done = true
	m.status.Phase = "recovered"
	m.status.Message = "Pre-update backup restored. Current data was retained in the displaced folder. Update NetherNet to a matching version before starting these older servers."
	e = m.save()
	m.mu.Unlock()
	return m.Status(), e
}
