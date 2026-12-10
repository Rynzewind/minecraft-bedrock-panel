package accounts

import (
	"context"
	"errors"
	"golang.org/x/oauth2"
	"nethernet-multi-server/internal/accountstore"
	"path/filepath"
	"sync"
	"testing"
)

type protector struct{}

func (protector) Protect(b []byte) ([]byte, error)   { return b, nil }
func (protector) Unprotect(b []byte) ([]byte, error) { return b, nil }
func testManager(t *testing.T, n int) *Manager {
	t.Helper()
	s := accountstore.New(filepath.Join(t.TempDir(), "a.json"), protector{})
	snap := accountstore.Snapshot{Version: 1}
	for i := 0; i < n; i++ {
		snap.Accounts = append(snap.Accounts, accountstore.Account{ID: string(rune('a' + i)), XUID: string(rune('1' + i)), Gamertag: "helper", EncryptedToken: "{}", Healthy: true, Order: i})
	}
	if err := s.Save(snap); err != nil {
		t.Fatal(err)
	}
	m, err := NewManager(s)
	if err != nil {
		t.Fatal(err)
	}
	m.tokens = func(context.Context, accountstore.Account) (oauth2.TokenSource, error) {
		return oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "ok"}), nil
	}
	return m
}
func TestAcquirePersistsStableAssignment(t *testing.T) {
	m := testManager(t, 2)
	a, err := m.Acquire(context.Background(), Player{XUID: "p1", Gamertag: "Sam"}, "Creative")
	if err != nil {
		t.Fatal(err)
	}
	id := a.Account.ID
	a.Release()
	b, err := m.Acquire(context.Background(), Player{XUID: "p1", Gamertag: "Sam"}, "Survival")
	if err != nil {
		t.Fatal(err)
	}
	defer b.Release()
	if b.Account.ID != id {
		t.Fatalf("assignment changed %s to %s", id, b.Account.ID)
	}
}

func TestDisabledWorldRejectedBeforeAccountToken(t *testing.T) {
	m := testManager(t, 1)
	m.SetServerDisabledChecker(func(name string) bool { return name == "Test" })
	tokens := m.tokens
	m.tokens = func(context.Context, accountstore.Account) (oauth2.TokenSource, error) {
		t.Fatal("disabled join requested a token")
		return nil, nil
	}
	if _, err := m.Acquire(context.Background(), Player{XUID: "p"}, "Test"); !errors.Is(err, ErrServerDisabled) {
		t.Fatal(err)
	}
	if snap := m.Snapshot(); len(snap.Players) != 0 || len(snap.Active) != 0 {
		t.Fatal("disabled join changed player state")
	}
	m.tokens = tokens
	l, err := m.Acquire(context.Background(), Player{XUID: "p"}, "Survival")
	if err != nil {
		t.Fatal(err)
	}
	l.Release()
}

func TestSharedDisplayNameUsesWorldIDForLeasesAndMaintenance(t *testing.T) {
	m := testManager(t, 2)
	m.SetServerNames(map[string]string{"alpha": "Shared", "beta": "Shared", "other": "Unique"})
	if _, err := m.Acquire(context.Background(), Player{XUID: "ambiguous"}, "Shared"); err == nil {
		t.Fatal("ambiguous name admitted")
	}
	release, err := m.BeginServerMaintenance("alpha")
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err = m.Acquire(context.Background(), Player{XUID: "p"}, "alpha"); !errors.Is(err, ErrServerMaintenance) {
		t.Fatal(err)
	}
	lease, err := m.Acquire(context.Background(), Player{XUID: "p"}, "beta")
	if err != nil {
		t.Fatal(err)
	}
	defer lease.Release()
	active := m.Snapshot().Active[0]
	if active.ServerID != "beta" || active.Server != "Shared" {
		t.Fatalf("incorrect ID and display label: %+v", active)
	}
	if _, err = m.BeginServerMaintenance("beta"); !errors.Is(err, ErrPlayerActive) {
		t.Fatal("active sibling unprotected", err)
	}
	if m.LastServerActivity("beta").IsZero() || !m.LastServerActivity("alpha").IsZero() {
		t.Fatal("idle window shared across distinct IDs")
	}
	third, err := m.Acquire(context.Background(), Player{XUID: "q"}, "Unique")
	if err != nil {
		t.Fatal(err)
	}
	third.Release()
	if m.LastServerActivity("other").IsZero() {
		t.Fatal("legacy unique name lost ID")
	}
}
func TestConcurrentAcquireNeverDoubleLeases(t *testing.T) {
	m := testManager(t, 1)
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range []string{"p1", "p2"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			<-start
			l, e := m.Acquire(context.Background(), Player{XUID: id}, "Creative")
			if e == nil {
				defer l.Release()
			}
			errs <- e
		}(id)
	}
	close(start)
	wg.Wait()
	close(errs)
	success, exhausted := 0, 0
	for e := range errs {
		if e == nil {
			success++
		} else if errors.Is(e, ErrPoolExhausted) {
			exhausted++
		}
	}
	if success != 1 || exhausted != 1 {
		t.Fatalf("success=%d exhausted=%d", success, exhausted)
	}
}
