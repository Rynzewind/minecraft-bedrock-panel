package service

import (
	"context"
	"encoding/json"
	"nethernet-multi-server/internal/serversettings"
	"nethernet-multi-server/internal/supervisor"
)

type achievementSettings interface {
	Achievements(string) (serversettings.AchievementStatus, error)
	SetAchievements(context.Context, string, bool) (serversettings.AchievementStatus, error)
}

func (c *Controller) handleAchievements(ctx context.Context, method string, raw json.RawMessage) (any, error) {
	var p struct {
		ServerID string `json:"server_id"`
		Enabled  *bool  `json:"enabled"`
	}
	if e := json.Unmarshal(raw, &p); e != nil {
		return nil, coded{"invalid_request", "Invalid achievement settings request."}
	}
	m, ok := c.settings.(achievementSettings)
	if !ok || c.supervisor == nil {
		return nil, coded{"not_found", "Achievement controls are not configured."}
	}
	found := false
	for _, s := range c.supervisor.Statuses() {
		if s.ID == p.ServerID {
			found = true
			if method == "server.achievements.save" {
				if s.State != supervisor.Stopped || s.Players != 0 {
					return nil, coded{"server_running", "Stop this server before changing achievements. No players will be disconnected automatically."}
				}
				if c.manager != nil {
					for _, lease := range c.manager.Snapshot().Active {
						if lease.Server == s.Name {
							return nil, coded{"server_busy", "Wait for player connections to close before changing achievements."}
						}
					}
				}
			}
		}
	}
	if !found {
		return nil, coded{"not_found", "Server not found."}
	}
	if method == "server.achievements.get" {
		return m.Achievements(p.ServerID)
	}
	if p.Enabled == nil {
		return nil, coded{"invalid_request", "Select whether achievements should be enabled."}
	}
	return m.SetAchievements(ctx, p.ServerID, *p.Enabled)
}
