package main

import (
	"errors"
	"github.com/lxn/walk"
	"nethernet-multi-server/internal/serversettings"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestAchievementMonitorShowsObservedChangesAndUnknown(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &adminWindow{startHidden: true}
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer a.mw.Dispose()
	if a.survivalAchievementCheck == nil || a.survivalAchievementCheck.Enabled() {
		t.Fatal("read-only achievement indicator missing")
	}
	now := time.Now()
	status := serversettings.AchievementStatus{Enabled: true, CheckedAt: now, SavedAt: now.Add(-time.Minute)}
	a.applyAchievementStatus(status, nil)
	if a.survivalAchievementCheck.CheckState() != walk.CheckChecked {
		t.Fatal("enabled flags not shown")
	}
	status.Enabled = false
	a.applyAchievementStatus(status, nil)
	if a.survivalAchievementCheck.CheckState() != walk.CheckUnchecked || !strings.Contains(a.events.Text(), "Survival achievement flags changed: disabled") {
		t.Fatal("external change not reflected")
	}
	before := a.events.Text()
	a.applyAchievementStatus(status, nil)
	if a.events.Text() != before {
		t.Fatal("unchanged state generated duplicate events")
	}
	a.applyAchievementStatus(serversettings.AchievementStatus{}, errors.New("unavailable"))
	if a.survivalAchievementCheck.CheckState() != walk.CheckIndeterminate || !strings.Contains(a.survivalAchievementInfo.Text(), "Unknown") {
		t.Fatal("unavailable state displayed as enabled or disabled")
	}
	if a.survivalAchievementCheck.Enabled() {
		t.Fatal("display refresh allowed writing")
	}
}
