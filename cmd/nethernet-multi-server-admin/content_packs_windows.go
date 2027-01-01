package main

import (
	. "github.com/lxn/walk/declarative"
)

func (a *adminWindow) contentPacksTab() TabPage {
	a.packModel.worlds = a.cfg.Servers
	target := func() string { return worldIDAt(a.cfg.Servers, a.packWorld.CurrentIndex()) }
	return TabPage{Title: "Content Packs", Layout: VBox{}, Children: []Widget{
		TextLabel{Text: "Live manifests and world selections are authoritative. Related BP/RP components are grouped together; each world shows its own version and load evidence."},
		TableView{AssignTo: &a.packs, MinSize: Size{Height: 160}, StretchFactor: 1, Model: &a.packModel, MultiSelection: true, AlternatingRowBG: true, LastColumnStretched: true, Columns: worldColumns([]TableViewColumn{{Title: "Pack", Width: 190}, {Title: "Type", Width: 75}, {Title: "Version", Width: 75}, {Title: "UUID", Width: 245}}, a.cfg.Servers, 150), OnCurrentIndexChanged: a.updatePackActions, OnSelectedIndexesChanged: a.updatePackActions},
		Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{PushButton{Text: "Refresh / rescan", OnClicked: func() { a.call("packs.rescan", struct{}{}, "Live add-on inventory refreshed") }}, PushButton{Text: "Import add-ons...", OnClicked: a.importPack}, PushButton{AssignTo: &a.uninstallPackButton, Text: "Uninstall selected", OnClicked: a.uninstallPack}, HSpacer{}}},
		GroupBox{Title: "World pack settings", Layout: VBox{}, Children: []Widget{
			ComboBox{AssignTo: &a.packWorld, Model: worldNames(a.cfg.Servers), CurrentIndex: min(0, len(a.cfg.Servers)-1), OnCurrentIndexChanged: a.updatePackActions},
			Composite{Layout: Grid{Columns: 3, MarginsZero: true}, Children: []Widget{
				PushButton{AssignTo: &a.packEnable, Text: "Enable selected", OnClicked: func() { a.stagePack(target(), true) }},
				PushButton{AssignTo: &a.packRequired, Text: "Require packs", OnClicked: func() { a.stagePolicy(target(), true) }},
				PushButton{AssignTo: &a.packApply, Text: "Apply pending", OnClicked: func() { a.applyPacks(target()) }},
				PushButton{AssignTo: &a.packDisable, Text: "Disable selected", OnClicked: func() { a.stagePack(target(), false) }},
				PushButton{AssignTo: &a.packOptional, Text: "Make optional", OnClicked: func() { a.stagePolicy(target(), false) }},
				PushButton{AssignTo: &a.packCancel, Text: "Cancel pending", OnClicked: func() { a.cancelPending(target()) }},
			}},
		}},
	}}
}

func (a *adminWindow) updatePackActions() {
	if a.packCancel == nil || a.packWorld == nil || a.packs == nil {
		return
	}
	row, ok := a.serverByID(worldIDAt(a.cfg.Servers, a.packWorld.CurrentIndex()))
	selected := len(a.selectedPacks()) > 0
	a.uninstallPackButton.SetEnabled(selected && a.state.Connected)
	a.packEnable.SetEnabled(ok && selected)
	a.packDisable.SetEnabled(ok && selected)
	a.packRequired.SetEnabled(ok)
	a.packOptional.SetEnabled(ok)
	a.packApply.SetEnabled(ok && row.CanApplyPacks)
	a.packCancel.SetEnabled(ok && row.Pending != "")
}
