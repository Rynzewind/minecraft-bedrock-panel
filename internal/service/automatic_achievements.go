package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"nethernet-multi-server/internal/supervisor"
)

type achievementIdleWindow struct {
	Since, LastActivity time.Time
	Attempted           bool
}

// This is independent of the optional server/add-on updaters. It belongs to
// the helper and remains active when the administrator window is closed.
func (c *Controller) RunAutomaticAchievementRestore(ctx context.Context) {
	if c.automatic == nil {
		return
	}
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	var window achievementIdleWindow
	for {
		select {
		case <-ctx.Done():
			return
		case now := <-ticker.C:
			cycle, cancel := context.WithTimeout(ctx, 20*time.Minute)
			c.automaticAchievementTick(cycle, now, &window)
			cancel()
		}
	}
}

func (c *Controller) survivalState() (supervisor.Status, bool) {
	if c.supervisor != nil {
		for _, s := range c.supervisor.Statuses() {
			if s.ID == "survival" {
				return s, true
			}
		}
	}
	return supervisor.Status{}, false
}
func (c *Controller) survivalHasPlayers(s supervisor.Status) bool {
	if s.Players != 0 {
		return true
	}
	if c.manager != nil {
		for _, lease := range c.manager.Snapshot().Active {
			if lease.ServerID == s.ID {
				return true
			}
		}
	}
	return false
}
func (c *Controller) automaticAchievementTick(ctx context.Context, now time.Time, w *achievementIdleWindow) {
	c.operationMu.Lock()
	defer c.operationMu.Unlock()
	s, found := c.survivalState()
	if !found || s.Disabled {
		w.Since = time.Time{}
		w.Attempted = false
		return
	}
	if c.manager != nil {
		last := c.manager.LastServerActivity(s.ID)
		if last.After(w.LastActivity) {
			w.LastActivity = last
			w.Since = last
			w.Attempted = false
		}
	}
	if c.survivalHasPlayers(s) {
		w.Since = time.Time{}
		w.Attempted = false
		return
	}
	// Preserve Attempted across our own stop/restart. Repeated failures or
	// an add-on re-setting a flag must not cause an endless restart loop.
	if s.State != supervisor.Running || !s.Ready || c.automaticBlocked() || c.packs != nil && len(c.packs.Pending("survival")) > 0 || c.settings != nil && c.settings.Pending("survival") {
		w.Since = time.Time{}
		return
	}
	if w.Since.IsZero() {
		w.Since = now
		return
	}
	if w.Attempted || now.Sub(w.Since) < 5*time.Minute {
		return
	}
	m, ok := c.settings.(achievementSettings)
	if !ok {
		return
	}
	w.Attempted = true
	err := c.restoreEmptySurvival(ctx, m, now)
	message := "Survival clean-up complete: Survival mode, cheats off and achievement flags restored."
	if err != nil {
		message = "Survival clean-up needs attention: " + err.Error()
	}
	if c.automatic != nil {
		_ = c.automatic.RecordSurvivalCleanup(message)
	}
}

func (c *Controller) restoreEmptySurvival(ctx context.Context, m achievementSettings, now time.Time) (err error) {
	s, found := c.survivalState()
	if !found || s.Disabled || s.State != supervisor.Running || !s.Ready || c.survivalHasPlayers(s) {
		return errors.New("a player joined or Survival is not ready")
	}
	stop, ok := c.supervisor.(interface {
		StopIfEmpty(context.Context, string) error
	})
	if !ok {
		return errors.New("empty-server stop protection is unavailable")
	}
	if c.manager != nil {
		release, gateErr := c.manager.BeginServerMaintenanceAfterIdle(s.ID, now.Add(-5*time.Minute))
		if gateErr != nil {
			return gateErr
		}
		defer release()
	}
	// Register recovery before StopIfEmpty: a timeout can return while a clean
	// stop is still finishing. Never force-kill or strand that attempted stop.
	defer func() { err = errors.Join(err, c.restartAfterAchievementCleanup()) }()
	if err = stop.StopIfEmpty(ctx, "survival"); err != nil {
		return err
	}
	s, found = c.survivalState()
	if !found || s.State != supervisor.Stopped || c.survivalHasPlayers(s) {
		return errors.New("Survival did not stop safely")
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	// The flag may only become visible in the final world save. Always use
	// the verified backup/reset path after that save, not an earlier snapshot.
	_, err = m.SetAchievements(ctx, "survival", true)
	return err
}

func (c *Controller) restartAfterAchievementCleanup() error {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
	defer cancel()
	started := false
	for {
		s, found := c.survivalState()
		if !found {
			return errors.New("Survival disappeared during clean-up recovery")
		}
		switch s.State {
		case supervisor.Stopped, supervisor.Failed:
			if started {
				return fmt.Errorf("Survival did not stay running: %s", s.LastError)
			}
			if err := c.supervisor.Start(ctx, "survival"); err != nil {
				return fmt.Errorf("restart Survival: %w", err)
			}
			started = true
		case supervisor.Running:
			if s.Ready {
				return nil
			}
		case supervisor.Stopping, supervisor.Starting:
		default:
			return fmt.Errorf("unexpected Survival recovery state: %s", s.State)
		}
		select {
		case <-ctx.Done():
			return errors.New("Survival restart needs review; no process was force-stopped")
		case <-time.After(50 * time.Millisecond):
		}
	}
}
