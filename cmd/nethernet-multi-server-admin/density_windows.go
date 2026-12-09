package main

import (
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

// Keep the decoration small enough that short or scaled displays still have a
// useful working viewport. Font sizes remain native to the monitor DPI.
func minecraftAdministratorBanner() CustomWidget {
	return windowDPICustomWidget(CustomWidget{MinSize: Size{Height: 52}, MaxSize: Size{Height: 52}, InvalidatesOnResize: true, Paint: func(c *walk.Canvas, r walk.Rectangle) error {
		initMinecraftResources()
		if mcTexture != nil {
			c.FillRectangle(mcTexture, r)
		} else {
			c.FillRectangle(mcBackground, r)
		}
		if icon := mcIcons["grass"]; icon != nil {
			c.DrawImageStretched(icon, walk.Rectangle{X: 12, Y: 10, Width: 30, Height: 30})
		}
		minecraftPixelTitle(c, "NETHERNET", 54, 7, 3)
		c.DrawText("Minecraft Server Administrator", mcBody, mc.muted, walk.Rectangle{X: 54, Y: 32, Width: max(0, r.Width-66), Height: 16}, walk.TextLeft|walk.TextSingleLine)
		brush, err := walk.NewSolidColorBrush(mc.green)
		if err != nil {
			return err
		}
		defer brush.Dispose()
		return c.FillRectangle(brush, walk.Rectangle{Y: 50, Width: r.Width, Height: 2})
	}})
}

func administratorActivityHeight(clientHeight, dpi int) int {
	return max(72*dpi/96, min(112*dpi/96, clientHeight/6))
}
func installAdministratorDensity(a *adminWindow) {
	updating := false
	resize := func() {
		if updating || a.mw.IsDisposed() || a.activity == nil {
			return
		}
		height := administratorActivityHeight(a.mw.ClientBoundsPixels().Height, a.mw.DPI())
		if a.activity.MinSizePixels().Height == height {
			return
		}
		updating = true
		defer func() { updating = false }()
		a.activity.SetMinMaxSizePixels(walk.Size{Height: height}, walk.Size{Height: height})
	}
	a.mw.SizeChanged().Attach(resize)
	a.mw.Starting().Attach(resize)
	resize()
}
