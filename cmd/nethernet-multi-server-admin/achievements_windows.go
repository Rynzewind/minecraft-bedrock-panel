package main

import (
	"context"
	"fmt"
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
	a.openAchievementsFor(row)
}

func (a *adminWindow) openSurvivalAchievements() {
	for _, row := range a.serverModel.rows {
		if row.ID == "survival" {
			a.openAchievementsFor(row)
			return
		}
	}
	walk.MsgBox(a.mw, "Achievements", "Survival status is unavailable. Wait for the panel to reconnect.", walk.MsgBoxIconInformation)
}

func (a *adminWindow) applyAchievementStatus(status serversettings.AchievementStatus, err error) {
	if a.survivalAchievementCheck == nil || a.survivalAchievementInfo == nil {
		return
	}
	if err != nil || status.CheckedAt.IsZero() {
		a.survivalAchievementCheck.SetCheckState(walk.CheckIndeterminate)
		a.survivalAchievementInfo.SetText("Unknown — waiting for a successful check")
		a.survivalAchievementKnown = false
		return
	}
	state := walk.CheckUnchecked
	word := "disabled"
	if status.Enabled {
		state = walk.CheckChecked
		word = "enabled"
	}
	a.survivalAchievementCheck.SetCheckState(state)
	a.survivalAchievementInfo.SetText(fmt.Sprintf("Saved flags %s · checked %s · world saved %s", word, status.CheckedAt.Local().Format("15:04:05"), status.SavedAt.Local().Format("15:04:05")))
	a.survivalAchievementCheck.SetToolTipText("Read-only status, checked every two seconds. In-game changes appear after the world saves. Use Change to restore flags while Survival is stopped.")
	if a.survivalAchievementKnown && a.survivalAchievementEnabled != status.Enabled {
		a.appendEvent("Survival achievement flags changed: " + word + " (latest saved world/settings check)")
	}
	a.survivalAchievementKnown = true
	a.survivalAchievementEnabled = status.Enabled
}

func (a *adminWindow) openAchievementsFor(row ServerRow) {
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
