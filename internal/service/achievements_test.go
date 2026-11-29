package service

import (
	"context"
	"encoding/json"
	"nethernet-multi-server/internal/serversettings"
	"nethernet-multi-server/internal/supervisor"
	"testing"
)

type fakeAchievementSettings struct {
	fakeSettings
	called  bool
	enabled bool
}

func (f *fakeAchievementSettings) Achievements(string) (serversettings.AchievementStatus, error) {
	return serversettings.AchievementStatus{}, nil
}
func (f *fakeAchievementSettings) SetAchievements(_ context.Context, _ string, on bool) (serversettings.AchievementStatus, error) {
	f.called = true
	f.enabled = on
	return serversettings.AchievementStatus{Enabled: on}, nil
}

type achievementSupervisor struct {
	fakeSupervisor
	state   supervisor.State
	players int
}

func (s *achievementSupervisor) Statuses() []supervisor.Status {
	return []supervisor.Status{{ID: "survival", State: s.state, Players: s.players}}
}
func TestAchievementsRequireStoppedServerAndExplicitSelection(t *testing.T) {
	for _, state := range []supervisor.State{supervisor.Running, supervisor.Starting, supervisor.Stopping, supervisor.Failed, supervisor.ExternallyRunning, supervisor.Stopped} {
		m := &fakeAchievementSettings{}
		c := &Controller{supervisor: &achievementSupervisor{state: state}, settings: m}
		_, err := c.Handle(context.Background(), "server.achievements.save", json.RawMessage(`{"server_id":"survival","enabled":true}`))
		if state == supervisor.Stopped {
			if err != nil || !m.called || !m.enabled {
				t.Fatal(state, err)
			}
		} else if err == nil || m.called {
			t.Fatal("unsafe state accepted", state)
		}
	}
	m := &fakeAchievementSettings{}
	c := &Controller{supervisor: &achievementSupervisor{state: supervisor.Stopped}, settings: m}
	for _, request := range []string{`{"server_id":"survival"}`, `{"server_id":"missing","enabled":true}`} {
		if _, err := c.Handle(context.Background(), "server.achievements.save", json.RawMessage(request)); err == nil || m.called {
			t.Fatal("invalid selection accepted")
		}
	}
}
