package service

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"nethernet-multi-server/internal/accounts"
	"nethernet-multi-server/internal/accountstore"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/supervisor"
	"os"
	"path/filepath"
	"testing"
	"time"
)

type toggleSupervisor struct {
	autoTestSupervisor
	beforeStop func()
}

func (s *toggleSupervisor) SetDisabled(id string, disabled bool) error {
	for i := range s.states {
		if s.states[i].ID == id {
			s.states[i].Disabled = disabled
			return nil
		}
	}
	return errors.New("unknown server")
}
func (s *toggleSupervisor) StopIfEmpty(ctx context.Context, id string) error {
	if s.beforeStop != nil {
		s.beforeStop()
	}
	return s.autoTestSupervisor.StopIfEmpty(ctx, id)
}

func TestWorldTogglePersistsAndRefusesOccupiedOrBusyWorld(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.json")
	if err := os.WriteFile(path, []byte(`{"servers":[{"id":"test","name":"Test World"},{"id":"survival","name":"Survival"}]}`), 0600); err != nil {
		t.Fatal(err)
	}
	store := accountstore.New(filepath.Join(t.TempDir(), "accounts.json"), plainProtector{})
	if err := store.Save(accountstore.Snapshot{Version: 1, Accounts: []accountstore.Account{{ID: "a", Gamertag: "Helper", XUID: "123", Healthy: true, EncryptedToken: `{"access_token":"fixture","refresh_token":"fixture","expiry":"2099-01-01T00:00:00Z"}`}}}); err != nil {
		t.Fatal(err)
	}
	manager, err := accounts.NewManager(store)
	if err != nil {
		t.Fatal(err)
	}
	s := &toggleSupervisor{autoTestSupervisor: autoTestSupervisor{states: []supervisor.Status{{ID: "test", Name: "Test World", State: supervisor.Running, Ready: true}, {ID: "survival", Name: "Survival", State: supervisor.Running, Players: 2}}}}
	c := NewManagedController(store, manager, nil, s, nil)
	c.SetServerConfigPath(path)
	manager.SetServerDisabledChecker(func(id string) bool { return id == "test" && s.states[0].Disabled })
	ctx := context.Background()
	toggle := func(on bool) error {
		p, _ := json.Marshal(map[string]any{"enabled": on, "server_id": "test"})
		_, err := c.Handle(ctx, "server.set_enabled", p)
		return err
	}
	for _, raw := range []string{`{"server_id":"missing","enabled":false}`, `{"server_id":"test"}`} {
		if _, err = c.Handle(ctx, "server.set_enabled", json.RawMessage(raw)); err == nil {
			t.Fatal("invalid request accepted:", raw)
		}
	}
	c.migration = &fakeMigration{busy: true}
	if err = toggle(false); err == nil {
		t.Fatal("changed availability during snapshot")
	}
	c.migration = nil
	c.updates = fakeUpdates{recovery: true}
	if err = toggle(false); err == nil {
		t.Fatal("changed availability during update recovery")
	}
	c.updates = nil
	s.states[0].Players = 1
	if err = toggle(false); err == nil {
		t.Fatal("disabled occupied world")
	}
	s.states[0].Players = 0
	lease, err := manager.Acquire(ctx, accounts.Player{XUID: "player"}, "Test World")
	if err != nil {
		t.Fatal(err)
	}
	if err = toggle(false); err == nil {
		t.Fatal("disabled world with active lease")
	}
	lease.Release()
	if s.stops != 0 || s.states[0].Disabled {
		t.Fatal("failed checks changed world")
	}
	persisted := func() bool {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var cfg config.Config
		if err = json.Unmarshal(b, &cfg); err != nil {
			t.Fatal(err)
		}
		return cfg.Servers[0].Disabled
	}
	s.beforeStop = func() {
		if !persisted() || !s.states[0].Disabled {
			t.Fatal("stop preceded availability gate")
		}
		if _, joinErr := manager.Acquire(ctx, accounts.Player{XUID: "late"}, "Test World"); !errors.Is(joinErr, accounts.ErrServerMaintenance) && !errors.Is(joinErr, accounts.ErrServerDisabled) {
			t.Fatalf("join passed gate: %v", joinErr)
		}
	}
	s.refuse = "test"
	if err = toggle(false); err == nil || persisted() || s.states[0].Disabled {
		t.Fatal("failed stop did not roll back", err)
	}
	s.refuse = ""
	if err = toggle(false); err != nil {
		t.Fatal(err)
	}
	if err = toggle(false); err != nil {
		t.Fatal("retry disable:", err)
	}
	if s.stops != 1 || !persisted() || s.states[0].State != supervisor.Stopped {
		t.Fatal("world did not stay disabled")
	}
	if _, err = manager.Acquire(ctx, accounts.Player{XUID: "late"}, "Test World"); !errors.Is(err, accounts.ErrServerDisabled) {
		t.Fatal("disabled world admitted a player", err)
	}
	if err = toggle(true); err != nil {
		t.Fatal(err)
	}
	if err = toggle(true); err != nil {
		t.Fatal("retry enable:", err)
	}
	if s.starts != 1 || persisted() || s.states[0].State != supervisor.Running || s.states[1].Players != 2 || s.states[1].State != supervisor.Running {
		t.Fatal("wrong world availability after enable", s.states)
	}
	if files, err := os.ReadDir(root); err != nil || len(files) != 1 {
		t.Fatal("unexpected backup or artifact", files, err)
	}
}

type delayedStopProcess struct{ sent, exit chan struct{} }

func (p *delayedStopProcess) Start(context.Context, config.Process, io.Writer) (supervisor.Process, error) {
	return p, nil
}
func (p *delayedStopProcess) PID() int                    { return 123 }
func (p *delayedStopProcess) Write(b []byte) (int, error) { close(p.sent); return len(b), nil }
func (p *delayedStopProcess) Wait() error                 { <-p.exit; return nil }

func TestDisableAcceptedStopKeepsWorldGatedThroughDelayedExit(t *testing.T) {
	p := &delayedStopProcess{sent: make(chan struct{}), exit: make(chan struct{})}
	cfg := config.Config{Servers: []config.Server{{ID: "test", Name: "Test", Process: &config.Process{}}}}
	b, err := json.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "config.json")
	if err = os.WriteFile(path, b, 0600); err != nil {
		t.Fatal(err)
	}
	s := supervisor.New(cfg.Servers, p, supervisor.Options{StopTimeout: time.Minute})
	if err = s.Start(context.Background(), "test"); err != nil {
		t.Fatal(err)
	}
	c := NewManagedController(nil, nil, nil, s, nil)
	c.SetServerConfigPath(path)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := c.Handle(ctx, "server.set_enabled", json.RawMessage(`{"server_id":"test","enabled":false}`))
		result <- err
	}()
	select {
	case <-p.sent:
	case <-time.After(time.Second):
		t.Fatal("stop never sent")
	}
	cancel()
	if err = <-result; err == nil {
		t.Fatal("missing delayed-stop status")
	}
	during := s.Status("test")
	close(p.exit)
	deadline := time.Now().Add(time.Second)
	for s.Status("test").State != supervisor.Stopped && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	after := s.Status("test")
	b, err = os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(b, &cfg); err != nil {
		t.Fatal(err)
	}
	if !during.Disabled || during.State != supervisor.Stopping || !after.Disabled || after.State != supervisor.Stopped || !cfg.Servers[0].Disabled {
		t.Fatal("availability opened after accepting stop", during, after, cfg.Servers[0].Disabled)
	}
	if err = s.Start(context.Background(), "test"); err == nil {
		t.Fatal("automatic start reopened delayed stop")
	}
}
