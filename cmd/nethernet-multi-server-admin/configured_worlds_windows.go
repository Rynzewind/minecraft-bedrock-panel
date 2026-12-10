package main

import (
	"context"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"nethernet-multi-server/internal/config"
)

func worldNames(worlds []config.Server) []string {
	names := make([]string, len(worlds))
	for i, world := range worlds {
		names[i] = world.Name
	}
	return names
}

func worldIDAt(worlds []config.Server, index int) string {
	if index < 0 || index >= len(worlds) {
		return ""
	}
	return worlds[index].EffectiveID()
}

func worldColumns(before []TableViewColumn, worlds []config.Server, width int, after ...TableViewColumn) []TableViewColumn {
	for _, world := range worlds {
		before = append(before, TableViewColumn{Title: world.Name, Width: width})
	}
	return append(before, after...)
}

// Keep each checkbox paired with its configured ID even when display names change.
type worldCheck struct {
	id  string
	box *walk.CheckBox
}
type worldChecks []worldCheck

func (checks *worldChecks) controls(worlds []config.Server) Composite {
	*checks = make(worldChecks, len(worlds))
	children := make([]Widget, 0, len(worlds))
	for i, world := range worlds {
		c := &(*checks)[i]
		c.id = world.EffectiveID()
		children = append(children, CheckBox{AssignTo: &c.box, Text: world.Name})
	}
	return Composite{Layout: Grid{Columns: 2, MarginsZero: true}, Children: children}
}

func (checks worldChecks) selected() []string {
	var ids []string
	for _, c := range checks {
		if c.box != nil && c.box.Checked() {
			ids = append(ids, c.id)
		}
	}
	return ids
}

func (a *adminWindow) toggleSelectedWorld() {
	row, ok := a.selectedServer()
	if !ok || !row.CanToggle {
		return
	}
	enabled := row.Disabled
	message := "Disable " + row.Name + "? This stops the empty world and keeps its files, settings and add-ons. It will stay disabled until enabled again."
	if enabled {
		message = "Enable and start " + row.Name + " using its saved world and settings?"
	}
	if walk.MsgBox(a.mw, "World availability", message, walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
		return
	}
	a.runServerOperation(row, "server.set_enabled", func(ctx context.Context) error {
		return a.client.Call(ctx, "server.set_enabled", map[string]any{"server_id": row.ID, "enabled": enabled}, nil)
	})
}
