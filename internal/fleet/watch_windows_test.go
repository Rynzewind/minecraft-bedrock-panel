//go:build windows

package fleet

import (
	"nethernet-multi-server/internal/supervisor"
	"testing"
	"time"
)

func TestWatchIntent(t *testing.T) {
	for _, tc := range []struct {
		name                            string
		code                            uint32
		state                           supervisor.State
		disabled, pending, manual, want bool
	}{
		{"crash", 2, supervisor.Stopped, false, false, false, true},
		{"clean", 0, supervisor.Stopped, false, false, false, false},
		{"disabled", 2, supervisor.Stopped, true, false, false, false},
		{"pending", 2, supervisor.Stopped, false, true, false, false},
		{"deliberate stop", 2, supervisor.Stopped, false, false, true, false},
		{"already running", 2, supervisor.Running, false, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := Watch{}
			s := supervisor.Status{ID: "survival", State: supervisor.Running}
			w.observe(s)
			if tc.manual {
				s.State = supervisor.Stopping
				w.observe(s)
			}
			w.exit(tc.code)
			s.State = tc.state
			s.Disabled = tc.disabled
			s.Pending = tc.pending
			if w.observe(s) != tc.want {
				t.Fatal("unexpected restart decision")
			}
			if w.observe(supervisor.Status{ID: "other", State: supervisor.Stopped}) {
				t.Fatal("unobserved world")
			}
			s.Started = time.Now()
			s.State = supervisor.Stopped
			if w.observe(s) {
				t.Fatal("stopped after relaunch")
			}
		})
	}
}
func TestObservedFailure(t *testing.T) {
	w := Watch{}
	s := supervisor.Status{ID: "test", State: supervisor.Running}
	w.observe(s)
	s.State = supervisor.Failed
	if !w.observe(s) {
		t.Fatal("failure missed")
	}
	s.State = supervisor.Stopped
	if w.observe(s) {
		t.Fatal("manual stop")
	}
}
