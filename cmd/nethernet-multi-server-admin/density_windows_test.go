package main

import (
	"github.com/lxn/walk"
	"github.com/lxn/win"
	"nethernet-multi-server/internal/autoupdate"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func TestActivityDensityTracksDPIWithoutConsumingPage(t *testing.T) {
	for _, dpi := range []int{96, 120, 144, 192, 288} {
		for _, logicalHeight := range []int{420, 600, 900, 1440} {
			got := administratorActivityHeight(logicalHeight*dpi/96, dpi)
			if got < 72*dpi/96 || got > 112*dpi/96 {
				t.Fatalf("activity height %d at dpi %d", got, dpi)
			}
		}
	}
}
func TestLongUpdateMessagesWrapInsideViewport(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &adminWindow{startHidden: true}
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer a.mw.Dispose()
	a.navigation.SetCurrentIndex(5)
	a.updates.applyAutomatic(autoupdate.Settings{Message: strings.Repeat("A long server and add-on update status message. ", 8), SurvivalCleanupMessage: "Survival clean-up complete: Survival mode, cheats off and achievement flags restored."})
	a.mw.SetBoundsPixels(walk.Rectangle{Width: a.mw.IntFrom96DPI(900), Height: a.mw.IntFrom96DPI(600)})
	time.AfterFunc(400*time.Millisecond, func() {
		a.mw.Synchronize(func() {
			view := a.navigation.Pages().At(5).Children().At(0).(*walk.ScrollView)
			var clip win.RECT
			var origin win.POINT
			win.GetClientRect(view.Handle(), &clip)
			win.ClientToScreen(view.Handle(), &origin)
			var label win.RECT
			win.GetWindowRect(a.updates.autoMessage.Handle(), &label)
			if label.Left < origin.X || label.Right > origin.X+clip.Right {
				t.Errorf("status spills outside viewport: label=%+v client=%+v origin=%+v", label, clip, origin)
			}
			var scroll win.SCROLLINFO
			scroll.CbSize = uint32(unsafe.Sizeof(scroll))
			scroll.FMask = win.SIF_RANGE | win.SIF_PAGE
			win.GetScrollInfo(view.Handle(), win.SB_HORZ, &scroll)
			if scroll.NPage > 0 && scroll.NMax+1 > int32(scroll.NPage) {
				t.Errorf("long status forces page horizontal scrolling: %+v", scroll)
			}
			if view.BoundsPixels().Height < a.mw.IntFrom96DPI(180) {
				t.Errorf("working viewport collapsed: %+v", view.BoundsPixels())
			}
			a.mw.Close()
		})
	})
	a.mw.Run()
}
