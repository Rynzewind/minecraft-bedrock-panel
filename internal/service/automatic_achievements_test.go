package service

import (
	"context"
	"errors"
	"nethernet-multi-server/internal/serversettings"
	"nethernet-multi-server/internal/supervisor"
	"strings"
	"testing"
	"time"
)

type cleanupSettings struct {
	fakeSettings
	calls              int
	fail, valuePending bool
}

func (m *cleanupSettings) Pending(string) bool { return m.valuePending }
func (m *cleanupSettings) Achievements(string) (serversettings.AchievementStatus, error) {
	return serversettings.AchievementStatus{Enabled: true}, nil
}
func (m *cleanupSettings) SetAchievements(_ context.Context, id string, on bool) (serversettings.AchievementStatus, error) {
	if id != "survival" || !on {
		return serversettings.AchievementStatus{}, errors.New("unexpected reset")
	}
	m.calls++
	if m.fail {
		return serversettings.AchievementStatus{}, errors.New("backup failed")
	}
	return serversettings.AchievementStatus{Enabled: true}, nil
}
func cleanupController(t *testing.T) (*Controller, *autoTestSupervisor, *cleanupSettings) {
	c, s := autoController(t)
	no := false
	c.automatic.Set(&no, &no)
	m := &cleanupSettings{}
	c.settings = m
	return c, s, m
}
func TestSurvivalCleanupAlwaysRunsAfterFiveEmptyMinutesAndOnlyOnce(t *testing.T) {
	c, s, m := cleanupController(t)
	s.states[0].Players = 3 // Creative players must not block Survival.
	now := time.Now()
	w := achievementIdleWindow{}
	c.automaticAchievementTick(context.Background(), now, &w)
	c.automaticAchievementTick(context.Background(), now.Add(299*time.Second), &w)
	if m.calls != 0 || s.stops != 0 {
		t.Fatal("cleanup ran early")
	}
	c.automaticAchievementTick(context.Background(), now.Add(5*time.Minute), &w)
	if m.calls != 1 || s.stops != 1 || s.starts != 1 || s.states[0].Players != 3 || s.states[0].State != supervisor.Running {
		t.Fatal("wrong cleanup scope", m.calls, s)
	}
	c.automaticAchievementTick(context.Background(), now.Add(time.Hour), &w)
	if m.calls != 1 {
		t.Fatal("idle restart loop")
	}
	if !strings.Contains(c.automatic.Get().SurvivalCleanupMessage, "complete") {
		t.Fatal("cleanup result not recorded")
	}
	s.states[1].Players = 1
	c.automaticAchievementTick(context.Background(), now.Add(61*time.Minute), &w)
	s.states[1].Players = 0
	c.automaticAchievementTick(context.Background(), now.Add(62*time.Minute), &w)
	c.automaticAchievementTick(context.Background(), now.Add(67*time.Minute), &w)
	if m.calls != 2 {
		t.Fatal("new empty period was not cleaned up")
	}
}
func TestSurvivalCleanupDefersPlayersMaintenanceAndPendingChanges(t *testing.T) {
	for _, scenario := range []string{"players", "not-ready", "stopped", "update", "pending"} {
		t.Run(scenario, func(t *testing.T) {
			c, s, m := cleanupController(t)
			switch scenario {
			case "players":
				s.states[1].Players = 1
			case "not-ready":
				s.states[1].Ready = false
			case "stopped":
				s.states[1].State = supervisor.Stopped
			case "update":
				c.updates = fakeUpdates{busy: true}
			case "pending":
				m.valuePending = true
			}
			w := achievementIdleWindow{Since: time.Now().Add(-time.Hour)}
			c.automaticAchievementTick(context.Background(), time.Now(), &w)
			if m.calls != 0 || s.stops != 0 {
				t.Fatal("unsafe cleanup", scenario)
			}
		})
	}
}
func TestSurvivalCleanupRejoinAndBackupFailureDoNotStrandWorld(t *testing.T) {
	for _, scenario := range []string{"join", "backup"} {
		t.Run(scenario, func(t *testing.T) {
			c, s, m := cleanupController(t)
			if scenario == "join" {
				s.refuse = "survival"
			} else {
				m.fail = true
			}
			w := achievementIdleWindow{Since: time.Now().Add(-time.Hour)}
			c.automaticAchievementTick(context.Background(), time.Now(), &w)
			if s.states[1].State != supervisor.Running {
				t.Fatal("world stranded")
			}
			if scenario == "join" && m.calls != 0 {
				t.Fatal("changed world after a rejoin")
			}
			if scenario == "backup" && s.starts != 1 {
				t.Fatal("backup failure did not restore running state")
			}
			if !strings.Contains(c.automatic.Get().SurvivalCleanupMessage, "attention") {
				t.Fatal("failure hidden")
			}
		})
	}
}
func TestSurvivalCleanupInterruptedStopRecovers(t *testing.T) {
	c, base, m := cleanupController(t)
	s := &interruptedAutoSupervisor{autoTestSupervisor: *base}
	c.supervisor = s
	w := achievementIdleWindow{Since: time.Now().Add(-time.Hour)}
	c.automaticAchievementTick(context.Background(), time.Now(), &w)
	if m.calls != 0 || s.starts != 1 || s.states[1].State != supervisor.Running {
		t.Fatal("interrupted stop recovery failed")
	}
}
