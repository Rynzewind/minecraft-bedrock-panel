//go:build windows

package fleet

import (
	"context"
	"golang.org/x/sys/windows"
	"nethernet-multi-server/internal/supervisor"
	"os"
	"path/filepath"
	"time"
)

// Watch only restores observed running worlds following abnormal helper exit.
// A new helper alone is never evidence that a stopped world should start.
type Watch struct {
	Host   *NativeHost
	handle windows.Handle
	wanted map[string]bool
	lost   bool
	retry  Recovery
	limits map[string]*Recovery
	since  time.Time
}

func (w *Watch) exit(code uint32) {
	w.lost = code != 0 && len(w.wanted) > 0
	if !w.lost {
		w.wanted = nil
	}
	w.since = time.Now()
}
func (w *Watch) observe(s supervisor.Status) bool {
	if w.wanted == nil {
		w.wanted = map[string]bool{}
	}
	if s.Disabled || s.Pending {
		delete(w.wanted, s.ID)
		return false
	}
	switch s.State {
	case supervisor.Running, supervisor.Starting:
		w.wanted[s.ID] = true
	case supervisor.Failed:
		return w.wanted[s.ID]
	case supervisor.Stopped:
		if w.lost && s.Started.IsZero() {
			return w.wanted[s.ID]
		}
		delete(w.wanted, s.ID)
	default:
		delete(w.wanted, s.ID)
	}
	return false
}
func (w *Watch) Step(parent context.Context, log func(string, ...any)) {
	h := w.Host
	if w.handle != 0 {
		r, e := windows.WaitForSingleObject(w.handle, 0)
		if e != nil {
			return
		}
		if r == windows.WAIT_OBJECT_0 {
			var code uint32
			if windows.GetExitCodeProcess(w.handle, &code) != nil {
				return
			}
			windows.CloseHandle(w.handle)
			w.handle = 0
			w.exit(code)
			log("Helper exited code=%d recovery=%t", code, w.lost)
		}
	}
	if w.lost && time.Since(w.since) > 15*time.Minute {
		w.exit(0)
		log("Recovery expired")
	}
	for _, name := range []string{"installation-retired", "migration-activation-required", "network-maintenance", "pause-recovery"} {
		if _, e := os.Stat(filepath.Join(filepath.Dir(h.Directory), name)); !os.IsNotExist(e) {
			w.exit(0)
			return
		}
	}
	if w.lost && time.Since(w.since) < 20*time.Second {
		return
	}
	if w.handle == 0 {
		ids, e := h.helperPIDs()
		if e != nil {
			return
		}
		if len(ids) == 0 && w.lost && w.retry.Allow(time.Now()) {
			ctx, cancel := context.WithTimeout(parent, 90*time.Second)
			e = h.Ensure(ctx)
			cancel()
			if e != nil {
				log("Helper startup deferred: %v", e)
			}
			return
		}
		if len(ids) != 1 {
			return
		}
		handle, e := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, ids[0])
		if e != nil {
			return
		}
		w.handle = handle
		log("Attached helper pid=%d", ids[0])
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	var states []supervisor.Status
	if h.Client.Call(ctx, "servers.list", struct{}{}, &states) != nil {
		return
	}
	if r, e := windows.WaitForSingleObject(w.handle, 0); e != nil || r != uint32(windows.WAIT_TIMEOUT) {
		return
	}
	if w.limits == nil {
		w.limits = map[string]*Recovery{}
	}
	before := len(w.wanted)
	pending := false
	for _, s := range states {
		if !w.observe(s) {
			continue
		}
		if w.limits[s.ID] == nil {
			w.limits[s.ID] = &Recovery{}
		}
		if !w.limits[s.ID].Allow(time.Now()) {
			pending = true
			continue
		}
		err := h.Client.Call(ctx, "server.start", map[string]string{"server_id": s.ID}, nil)
		log("Recovery start %s result=%v", s.ID, err)
		if err != nil {
			pending = true
		}
	}
	if len(w.wanted) != before {
		log("Tracking %d active worlds", len(w.wanted))
	}
	w.lost = w.lost && pending
}
