package main

import (
	"fmt"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"nethernet-multi-server/internal/addonupdates"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/contentpacks"
	"reflect"
	"sort"
	"strings"
)

type addonOverviewRow struct {
	UUID, Name, Type, Library, Status, Checked string
	Versions                                   map[string]string
}
type addonOverviewModel struct {
	walk.TableModelBase
	rows   []addonOverviewRow
	worlds []config.Server
}

func (m *addonOverviewModel) RowCount() int { return len(m.rows) }
func (m *addonOverviewModel) Value(r, c int) any {
	if r < 0 || r >= len(m.rows) {
		return ""
	}
	v := m.rows[r]
	switch c {
	case 0:
		return v.Name
	case 1:
		return v.Type
	case 2:
		return v.Library
	case 3 + len(m.worlds):
		return v.Status
	case 4 + len(m.worlds):
		return v.Checked
	default:
		if id := worldIDAt(m.worlds, c-3); id != "" {
			return v.Versions[id]
		}
	}
	return ""
}
func addonStatusColor(status string) walk.Color {
	switch status {
	case "Up to date":
		return mc.green
	case "Outdated":
		return mc.red
	default:
		return mc.amber
	}
}
func (p *updatesPage) addonsTab() TabPage {
	p.addonModel.worlds = p.a.cfg.Servers
	return TabPage{Title: "Add-ons", Layout: VBox{}, Children: []Widget{
		Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{TextLabel{Text: "Installed add-ons", StretchFactor: 1}, PushButton{AssignTo: &p.quickUpdate, Text: "Update selected...", ToolTipText: "Download, verify and stage the selected red add-on", OnClicked: p.quickUpdateSelected}, PushButton{AssignTo: &p.quickUpdateAll, Text: "Update all verified...", ToolTipText: "Download, verify and stage every red add-on with a confirmed source", OnClicked: p.quickUpdateAllVerified}, PushButton{Text: "Check selected", OnClicked: p.checkAddon}, PushButton{Text: "Check all linked", OnClicked: p.checkAllAddons}, PushButton{Text: "Refresh", OnClicked: p.loadSources}, PushButton{AssignTo: &p.settingsCog, Text: "⚙ Settings", ToolTipText: "API key, source links, manual reviews and staging", OnClicked: p.openAddonSettings}}},
		Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{
			PushButton{AssignTo: &p.addonGroupButtons[0], Text: "Up to date (0)", OnClicked: func() { p.toggleAddonGroup(0) }},
			PushButton{AssignTo: &p.addonGroupButtons[1], Text: "Unknown (0)", OnClicked: func() { p.toggleAddonGroup(1) }},
			PushButton{AssignTo: &p.addonGroupButtons[2], Text: "Out of date (0)", OnClicked: func() { p.toggleAddonGroup(2) }},
			PushButton{AssignTo: &p.addonGroupButtons[3], Text: "Custom / protected (0)", OnClicked: func() { p.toggleAddonGroup(3) }},
		}},
		TextLabel{Text: "Green: up to date • Red: outdated • Amber: unknown. Custom / protected packs require manual review. Use the group buttons to expand or collapse results. Checks verify source manifests without installing anything. Last-check evidence expires after 24 hours."},
		TableView{AssignTo: &p.addonTable, Model: &p.addonModel, StretchFactor: 1, MinSize: Size{Height: 160}, AlternatingRowBG: true, LastColumnStretched: true, Columns: worldColumns([]TableViewColumn{{Title: "Add-on", Width: 290}, {Title: "Type", Width: 80}, {Title: "Library", Width: 90}}, p.a.cfg.Servers, 140, TableViewColumn{Title: "Update status", Width: 120}, TableViewColumn{Title: "Last checked", Width: 150})},
		TextEdit{AssignTo: &p.addonLog, ReadOnly: true, MinSize: Size{Height: 55}, MaxSize: Size{Height: 85}, Text: "Select a pack to check its source. Configure sources and manual reviews using the cogwheel."},
	}}
}
func (p *updatesPage) setAddonMessage(text string) {
	if p.addonLog != nil {
		p.addonLog.SetText(text)
	}
	if p.settingsLog != nil {
		p.settingsLog.SetText(text)
	}
}
func (p *updatesPage) renderAddonOverview(selected string) {
	rows := []addonOverviewRow{}
	for _, pack := range p.packs {
		source := p.records[pack.UUID]
		if !p.keyConfigured {
			source.LatestCheckOK = false
		}
		states := []addonupdates.VersionState{}
		values := map[string]string{}
		for _, world := range p.a.cfg.Servers {
			id := world.EffectiveID()
			s := pack.Servers[id]
			states = append(states, addonupdates.VersionState{Enabled: s.Enabled, Known: s.VersionKnown, Version: s.Version})
			text := "Disabled"
			if s.Enabled {
				text = "Unknown"
				if s.VersionKnown {
					text = versionText(s.Version)
				}
			}
			if s.Pending != nil {
				text += " (pending)"
			}
			values[id] = text
		}
		checked := "Never"
		if !source.LastChecked.IsZero() {
			checked = source.LastChecked.Local().Format("02 Jan 2006 15:04")
		}
		rows = append(rows, addonOverviewRow{UUID: pack.UUID, Name: pack.Name, Type: string(pack.Type), Library: versionText(pack.Version), Versions: values, Status: addonupdates.OverviewStatus(pack.Version, states, source), Checked: checked})
	}
	sortAddonOverviewRows(rows)
	p.addonAllRows = rows
	var counts [4]int
	for _, row := range rows {
		counts[addonResultGroup(row.Status)]++
	}
	labels := []string{"Up to date", "Unknown", "Out of date", "Custom / protected"}
	for i, button := range p.addonGroupButtons {
		if button != nil {
			state := "Hide"
			if p.addonCollapsed[i] {
				state = "Show"
			}
			button.SetText(fmt.Sprintf("%s %s (%d)", state, labels[i], counts[i]))
		}
	}
	rows = visibleAddonRows(rows, p.addonCollapsed)
	p.addonModel.set(rows)
	if p.addonTable != nil {
		restored := -1
		for i, r := range rows {
			if r.UUID == selected {
				restored = i
				break
			}
		}
		p.addonTable.SetCurrentIndex(restored)
	}
}
func (p *updatesPage) refreshAddonOverview() {
	p.addonLoadGeneration++
	generation := p.addonLoadGeneration
	selected := p.selectedAddon()
	go func() {
		ctx, cancel := timeoutContext()
		defer cancel()
		var packs []contentpacks.InventoryItem
		var records map[string]addonupdates.Source
		var status addonupdates.KeyStatus
		e := p.a.client.Call(ctx, "packs.list", struct{}{}, &packs)
		if e == nil {
			e = p.a.client.Call(ctx, "addons.sources.records", struct{}{}, &records)
		}
		if e == nil {
			e = p.a.client.Call(ctx, "addons.credentials.status", struct{}{}, &status)
		}
		p.a.sync(func() {
			if generation != p.addonLoadGeneration {
				return
			}
			if current := p.selectedAddon(); current != "" {
				selected = current
			}
			p.keyConfigured = status.Configured
			if e != nil {
				p.setAddonMessage(e.Error())
				p.records = nil
				p.renderAddonOverview(selected)
				return
			}
			p.packs = packs
			p.records = records
			p.renderAddonOverview(selected)
		})
	}()
}
func (p *updatesPage) createAddonSettings() (*walk.Dialog, error) {
	if p.settingsDialog != nil {
		return p.settingsDialog, nil
	}
	selected := p.selectedAddon()
	page := p.addonSettingsTab()
	spec := themedDialog{AssignTo: &p.settingsDialog, Title: "Add-on update settings", MinSize: Size{Width: 600, Height: 380}, Size: Size{Width: 850, Height: 740}, Layout: VBox{}, Children: []Widget{ScrollView{Layout: VBox{}, StretchFactor: 1, Children: page.Children}, Composite{Layout: HBox{MarginsZero: true}, Children: []Widget{HSpacer{}, PushButton{Text: "Close", OnClicked: func() {
		if !p.addonBusy {
			p.settingsDialog.Accept()
		}
	}}}}}}
	if e := spec.Create(p.a.mw); e != nil {
		return nil, e
	}
	dlg := p.settingsDialog
	dlg.Starting().Attach(func() { fitAddonSettingsDialogToWorkArea(dlg) })
	dlg.Closing().Attach(func(cancel *bool, _ walk.CloseReason) { *cancel = p.addonBusy })
	p.populateAddonSettings(selected)
	return dlg, nil
}
func (p *updatesPage) openAddonSettings() {
	if p.addonBusy {
		p.setAddonMessage("Wait for the current check to finish before opening settings.")
		return
	}
	dlg, e := p.createAddonSettings()
	if e != nil {
		p.setAddonMessage(fmt.Sprint(e))
		return
	}
	p.loadSources()
	dlg.Run()
	dlg.Dispose()
	p.settingsDialog = nil
	p.apiKey = nil
	p.customPack = nil
	p.projectID = nil
	p.notes = nil
	p.keyInfo = nil
	p.channel = nil
	p.releases = nil
	p.targetWorlds = nil
	p.pack = nil
	p.source = nil
	p.sourceInfo = nil
	p.settingsLog = nil
	p.refreshAddonOverview()
}

func (p *updatesPage) addonOwner() walk.Form {
	if p.settingsDialog != nil {
		return p.settingsDialog
	}
	return p.a.mw
}

func (m *addonOverviewModel) set(rows []addonOverviewRow) {
	same := len(rows) == len(m.rows)
	if same {
		for i, r := range rows {
			if r.UUID != m.rows[i].UUID {
				same = false
				break
			}
		}
	}
	if !same {
		m.rows = rows
		m.PublishRowsReset()
		return
	}
	for i, r := range rows {
		if !reflect.DeepEqual(r, m.rows[i]) {
			m.rows[i] = r
			m.PublishRowChanged(i)
		}
	}
}

func sortAddonOverviewRows(rows []addonOverviewRow) {
	rank := func(status string) int {
		switch status {
		case "Up to date":
			return 0
		case "Outdated":
			return 2
		case "Custom / protected":
			return 3
		default:
			return 1
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rank(rows[i].Status), rank(rows[j].Status)
		if a != b {
			return a < b
		}
		if strings.ToLower(rows[i].Name) != strings.ToLower(rows[j].Name) {
			return strings.ToLower(rows[i].Name) < strings.ToLower(rows[j].Name)
		}
		return rows[i].UUID < rows[j].UUID
	})
}

func addonResultGroup(status string) int {
	switch status {
	case "Up to date":
		return 0
	case "Outdated":
		return 2
	case "Custom / protected":
		return 3
	default:
		return 1
	}
}
func visibleAddonRows(rows []addonOverviewRow, collapsed [4]bool) []addonOverviewRow {
	visible := make([]addonOverviewRow, 0, len(rows))
	for _, row := range rows {
		if !collapsed[addonResultGroup(row.Status)] {
			visible = append(visible, row)
		}
	}
	return visible
}
func (p *updatesPage) toggleAddonGroup(index int) {
	selected := p.selectedAddon()
	p.addonCollapsed[index] = !p.addonCollapsed[index]
	p.renderAddonOverview(selected)
}
