package accounts

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestServerMaintenanceProtectsExistingPlayersAndOnlyBlocksItsServer(t *testing.T) {
	m := testManager(t, 2)
	// A fast local lease can start and finish on the same Windows clock tick.
	before := time.Now().UTC().Add(-time.Second)
	lease, e := m.Acquire(context.Background(), Player{XUID: "survival-player"}, "Survival")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.BeginServerMaintenance("Survival"); !errors.Is(e, ErrPlayerActive) {
		t.Fatal("existing player not protected", e)
	}
	lease.Release()
	if _, err := m.BeginServerMaintenanceAfterIdle("Survival", before); !errors.Is(err, ErrRecentServerActivity) {
		t.Fatal("brief connection did not reset idle grace period", err)
	}
	if m.LastServerActivity("Survival").Before(before) {
		t.Fatal("brief connection was not recorded")
	}
	release, e := m.BeginServerMaintenance("Survival")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = m.Acquire(context.Background(), Player{XUID: "survival-player"}, "Survival"); !errors.Is(e, ErrServerMaintenance) {
		t.Fatal("join slipped through gate", e)
	}
	creative, e := m.Acquire(context.Background(), Player{XUID: "creative-player"}, "Creative")
	if e != nil {
		t.Fatal("Creative was blocked", e)
	}
	creative.Release()
	release()
	release()
	lease, e = m.Acquire(context.Background(), Player{XUID: "survival-player"}, "Survival")
	if e != nil {
		t.Fatal("gate was not released", e)
	}
	lease.Release()
}
func TestConcurrentJoinAndMaintenanceCannotBothWin(t *testing.T) {
	m := testManager(t, 1)
	var wg sync.WaitGroup
	start := make(chan struct{})
	var lease *Lease
	var release func()
	var joinErr, gateErr error
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		lease, joinErr = m.Acquire(context.Background(), Player{XUID: "player"}, "Survival")
	}()
	go func() { defer wg.Done(); <-start; release, gateErr = m.BeginServerMaintenance("Survival") }()
	close(start)
	wg.Wait()
	if joinErr == nil && gateErr == nil {
		t.Fatal("join and stop admission both won")
	}
	if lease != nil {
		defer lease.Release()
		if !errors.Is(gateErr, ErrPlayerActive) {
			t.Fatal(gateErr)
		}
	}
	if release != nil {
		defer release()
		if !errors.Is(joinErr, ErrServerMaintenance) {
			t.Fatal(joinErr)
		}
	}
}
