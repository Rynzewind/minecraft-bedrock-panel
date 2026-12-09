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

func TestAchievementMessageHasItsOwnFullWidthRow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &adminWindow{startHidden: true}
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer a.mw.Dispose()
	a.navigation.SetCurrentIndex(0)
	a.mw.SetBoundsPixels(walk.Rectangle{Width: a.mw.IntFrom96DPI(850), Height: a.mw.IntFrom96DPI(600)})
	now := time.Now()
	a.applyAchievementStatus(serversettings.AchievementStatus{Enabled: false, CheckedAt: now, SavedAt: now}, nil)
	time.AfterFunc(150*time.Millisecond, func() {
		a.mw.Synchronize(func() {
			if a.survivalAchievementCheck.BoundsPixels().Width < a.survivalAchievementCheck.IntFrom96DPI(340) {
				t.Error("achievement checkbox label is squeezed")
			}
			info := a.survivalAchievementInfo.BoundsPixels()
			if info.Width < a.survivalAchievementInfo.IntFrom96DPI(600) {
				t.Errorf("achievement message squeezed to %d pixels", info.Width)
			}
			canvas, err := a.survivalAchievementInfo.CreateCanvas()
			if err != nil {
				t.Fatal(err)
			}
			measured, _, err := canvas.MeasureTextPixels(a.survivalAchievementInfo.Text(), a.survivalAchievementInfo.Font(), walk.Rectangle{Width: info.Width, Height: 10000}, walk.TextWordbreak)
			canvas.Dispose()
			if err != nil {
				t.Fatal(err)
			}
			if info.Height < measured.Height {
				t.Errorf("achievement message height %d clips required %d", info.Height, measured.Height)
			}
			a.mw.Close()
		})
	})
	a.mw.Run()
}
