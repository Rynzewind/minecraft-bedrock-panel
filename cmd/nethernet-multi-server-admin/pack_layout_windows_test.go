package main

import (
	"runtime"
	"testing"
	"time"

	"github.com/lxn/walk"
	"github.com/lxn/win"
)

func TestContentPackListRemainsReadableAndActionsReachable(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	a := &adminWindow{startHidden: true}
	if err := a.create(); err != nil {
		t.Fatal(err)
	}
	defer a.mw.Dispose()
	a.navigation.SetCurrentIndex(1)
	a.mw.SetBoundsPixels(walk.Rectangle{Width: a.mw.IntFrom96DPI(850), Height: a.mw.IntFrom96DPI(600)})
	time.AfterFunc(300*time.Millisecond, func() {
		a.mw.Synchronize(func() {
			if a.packs.BoundsPixels().Height < a.packs.IntFrom96DPI(160) {
				t.Errorf("pack list collapsed to %d pixels", a.packs.BoundsPixels().Height)
			}
			view := a.navigation.Pages().At(1).Children().At(0).(*walk.ScrollView)
			for i := 0; i < 20; i++ {
				win.SendMessage(view.Handle(), win.WM_VSCROLL, win.SB_PAGEDOWN, 0)
			}
			time.AfterFunc(200*time.Millisecond, func() {
				a.mw.Synchronize(func() {
					for _, button := range []*walk.PushButton{a.applySurvival, a.cancelSurvival} {
						assertActionFitsAncestorClients(t, button, a.mw)
					}
					a.mw.Close()
				})
			})
		})
	})
	a.mw.Run()
}
