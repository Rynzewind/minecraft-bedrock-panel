package main

import (
	"context"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"nethernet-multi-server/internal/serversettings"
)

func (a *adminWindow) openAchievements() {
	row, ok := a.selectedServer()
	if !ok {
		walk.MsgBox(a.mw, "Achievements", "Select a server first.", walk.MsgBoxIconInformation)
		return
	}
	ctx, cancel := timeoutContext()
	defer cancel()
	var current serversettings.AchievementStatus
	if err := a.client.Call(ctx, "server.achievements.get", map[string]string{"server_id": row.ID}, &current); err != nil {
		walk.MsgBox(a.mw, "Achievements", err.Error(), walk.MsgBoxIconWarning)
		return
	}
	var dlg *walk.Dialog
	var toggle *walk.CheckBox
	accepted := false
	enabled := current.Enabled
	spec := themedDialog{AssignTo: &dlg, Title: "Achievements - " + row.Name, MinSize: Size{Width: 480, Height: 320}, Layout: VBox{}, Children: []Widget{
		ScrollView{Layout: VBox{}, StretchFactor: 1, Children: []Widget{
			TextLabel{Text: current.Message},
			CheckBox{AssignTo: &toggle, Text: "Enable achievements (Survival, cheats off)", Checked: enabled},
			TextLabel{Text: "Off allows cheats so an operator can give an individual player Creative. On resets the world achievement flags and forces returning players into Survival. Each change backs up the full world. Other world settings and add-ons may also affect achievements."},
			TextLabel{Text: "Stop this server using the Servers tab before applying. Your builds and inventories stay in the same world."},
		}},
		Composite{Layout: HBox{}, Children: []Widget{HSpacer{}, PushButton{Text: "Apply", Enabled: row.State == "stopped", OnClicked: func() { enabled = toggle.Checked(); accepted = true; dlg.Accept() }}, PushButton{Text: "Cancel", OnClicked: func() { dlg.Cancel() }}}},
	}}
	err := spec.Create(a.mw)
	if err != nil {
		a.appendEvent(err.Error())
		return
	}
	defer dlg.Dispose()
	dlg.Starting().Attach(func() { fitProgressDialogToWorkArea(dlg) })
	dlg.Run()
	if !accepted {
		return
	}
	a.runServerOperation(row, "settings.save", func(ctx context.Context) error {
		var result serversettings.AchievementStatus
		err := a.client.Call(ctx, "server.achievements.save", map[string]any{"server_id": row.ID, "enabled": enabled}, &result)
		if err == nil {
			a.sync(func() { a.appendEvent(result.Message + " Backup: " + result.Backup) })
		}
		return err
	})
}
