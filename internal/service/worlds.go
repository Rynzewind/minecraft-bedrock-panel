package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/supervisor"
)

func (c *Controller) SetServerConfigPath(path string) { c.serverConfigPath = path }

type worldControls interface {
	SetDisabled(string, bool) error
	StopIfEmpty(context.Context, string) error
}

// Handle serializes this mutation with other lifecycle, snapshot and update operations.
func (c *Controller) setWorldEnabled(ctx context.Context, raw json.RawMessage) error {
	var p struct {
		ServerID string `json:"server_id"`
		Enabled  *bool  `json:"enabled"`
	}
	if err := json.Unmarshal(raw, &p); err != nil || p.ServerID == "" || p.Enabled == nil {
		return coded{"invalid_request", "A server ID and enabled setting are required."}
	}
	controls, ok := c.supervisor.(worldControls)
	if !ok || c.serverConfigPath == "" {
		return errors.New("world availability controls are unavailable")
	}
	for _, s := range c.supervisor.Statuses() {
		if s.ID != p.ServerID {
			continue
		}
		disabled := !*p.Enabled
		if s.Disabled == disabled {
			if disabled && s.State == supervisor.Stopping {
				return fmt.Errorf("%s is disabled and still stopping", s.Name)
			}
			return nil
		}
		if s.State != supervisor.Running && s.State != supervisor.Stopped && s.State != supervisor.Failed {
			return fmt.Errorf("cannot change availability while %s is %s", s.Name, s.State)
		}
		if s.Players != 0 {
			return coded{"player_active", "Wait for players to leave this world."}
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		release, err := c.reserveEmptyWorlds([]supervisor.Status{s})
		if err != nil {
			return mapManagerError(err)
		}
		defer release()
		if err = config.SetServerDisabled(c.serverConfigPath, s.ID, disabled); err != nil {
			return err
		}
		if err = controls.SetDisabled(s.ID, disabled); err != nil {
			return errors.Join(err, config.SetServerDisabled(c.serverConfigPath, s.ID, s.Disabled))
		}
		if disabled && s.State == supervisor.Running {
			err = controls.StopIfEmpty(ctx, s.ID)
			if err != nil {
				// A timeout after the console accepted the command is not a
				// rejected stop. Keep the durable gate closed through its exit.
				for _, current := range c.supervisor.Statuses() {
					if current.ID != s.ID {
						continue
					}
					switch current.State {
					case supervisor.Stopped:
						return nil
					case supervisor.Stopping:
						return fmt.Errorf("%s is disabled and still stopping: %w", s.Name, err)
					case supervisor.Failed:
						return fmt.Errorf("%s is disabled and exited with an error: %w", s.Name, err)
					}
				}
			}
		}
		if !disabled && s.State != supervisor.Running {
			err = c.supervisor.Start(ctx, s.ID)
		}
		if err != nil {
			// Restore the durable decision before opening admission again.
			if persistErr := config.SetServerDisabled(c.serverConfigPath, s.ID, s.Disabled); persistErr != nil {
				return errors.Join(err, fmt.Errorf("restore saved availability: %w", persistErr))
			}
			return errors.Join(err, controls.SetDisabled(s.ID, s.Disabled))
		}
		return nil
	}
	return coded{"not_found", "Unknown world."}
}

// Keep the world's stable lease ID reserved until
// the backend transition and any rollback finish.
func (c *Controller) reserveEmptyWorlds(states []supervisor.Status) (func(), error) {
	var releases []func()
	release := func() {
		for _, unblock := range releases {
			unblock()
		}
	}
	if c.manager != nil {
		for _, s := range states {
			unblock, err := c.manager.BeginServerMaintenance(s.ID)
			if err != nil {
				release()
				return nil, err
			}
			releases = append(releases, unblock)
		}
	}
	return release, nil
}
