package main

import (
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
)

func (a *adminWindow) grantSelectedAccountOnlineAccess() {
	row, ok := a.accountRow()
	if !ok {
		a.appendEvent("Select an account first.")
		return
	}
	if row.XUID == "" || row.Gamertag == "" {
		a.appendEvent("That account must be authenticated before Online access can be granted.")
		return
	}
	var dlg *walk.Dialog
	var choices worldChecks
	var servers []string
	var save *walk.PushButton
	accepted := false
	_, err := (themedDialog{AssignTo: &dlg, Title: "Online access - " + row.PersonLabel, DefaultButton: &save, MinSize: Size{Width: 440, Height: 190}, Layout: VBox{}, Children: []Widget{
		TextLabel{Text: "Grant this authenticated Xbox account access through the Friends gateway:"},
		choices.controls(a.cfg.Servers),
		Composite{Layout: HBox{}, Children: []Widget{HSpacer{}, PushButton{AssignTo: &save, Text: "Save access", OnClicked: func() {
			servers = choices.selected()
			if len(servers) == 0 {
				walk.MsgBox(dlg, "Online access", "Choose at least one world.", walk.MsgBoxIconWarning)
				return
			}
			accepted = true
			dlg.Accept()
		}}, PushButton{Text: "Cancel", OnClicked: func() { dlg.Cancel() }}}},
	}}).Run(a.mw)
	if err != nil || !accepted {
		return
	}
	a.call("online.players.grant_account", map[string]any{"account_id": row.ID, "servers": servers}, "Online access saved for "+row.PersonLabel+".")
}
