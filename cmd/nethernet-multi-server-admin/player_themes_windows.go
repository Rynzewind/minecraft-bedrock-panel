package main

import (
	"errors"
	"github.com/lxn/walk"
	. "github.com/lxn/walk/declarative"
	"nethernet-multi-server/internal/playerthemes"
)

type themeTableModel struct {
	walk.TableModelBase
	serverID string
	rows     []playerthemes.Player
	change   func(server, xuid string, dark bool) error
}

func (m *themeTableModel) RowCount() int { return len(m.rows) }
func (m *themeTableModel) Value(row, col int) any {
	if row < 0 || row >= len(m.rows) {
		return ""
	}
	p := m.rows[row]
	switch col {
	case 1:
		if p.Gamertag == "" {
			return "Previous opt-in (join to identify)"
		}
		return p.Gamertag
	case 2:
		if p.Dark {
			return "Dark"
		}
		return "Light"
	case 3:
		return "Applies on next join"
	}
	return ""
}
func (m *themeTableModel) Checked(i int) bool { return i >= 0 && i < len(m.rows) && m.rows[i].Dark }
func (m *themeTableModel) SetChecked(i int, dark bool) error {
	if i < 0 || i >= len(m.rows) || m.serverID == "" || m.change == nil {
		return errors.New("select a server and player")
	}
	// Capture the immutable row identity before starting asynchronous pipe work.
	return m.change(m.serverID, m.rows[i].XUID, dark)
}
func (a *adminWindow) playerThemesGroup() Widget {
	a.themeModel.change = a.savePlayerTheme
	return GroupBox{Title: "Selected server's players", Layout: VBox{}, Children: []Widget{
		TextLabel{AssignTo: &a.themeInfo, Text: "Select a server. Dark Mode defaults to Light. Applies on next join."},
		TableView{AssignTo: &a.themePlayers, Model: &a.themeModel, CheckBoxes: true, Enabled: false, MinSize: Size{Height: 135}, AlternatingRowBG: true, LastColumnStretched: true,
			Columns: []TableViewColumn{{Title: "Dark Mode", Width: 90}, {Title: "Xbox gamertag", Width: 240}, {Title: "Next theme", Width: 100}, {Title: "When", Width: 190}}},
		TextLabel{Text: "All known players are shown, including offline players. Untick Dark Mode for the stock Light UI. Applies on next join; gameplay packs stay enabled."},
	}}
}
func (a *adminWindow) refreshPlayerThemes(serverID string) {
	if a.themePlayers == nil {
		return
	}
	if a.themeModel.serverID != serverID {
		a.themeSeq.Add(1)
		a.themeModel.serverID = serverID
		a.themeModel.rows = nil
		a.themeModel.PublishRowsReset()
	}
	a.themePlayers.SetEnabled(a.state.Connected && serverID != "" && !a.themeBusy)
	if serverID == "" {
		a.themeInfo.SetText("Select a server. Applies on next join.")
		return
	}
	if a.themeBusy {
		return
	}
	seq := a.themeSeq.Add(1)
	go func() {
		ctx, cancel := timeoutContext()
		defer cancel()
		var rows []playerthemes.Player
		err := a.client.Call(ctx, "players.theme.list", map[string]string{"server_id": serverID}, &rows)
		a.sync(func() {
			if a.closed.Load() || seq != a.themeSeq.Load() || a.themeModel.serverID != serverID || a.themeBusy {
				return
			}
			if err != nil {
				a.themePlayers.SetEnabled(false)
				a.themeInfo.SetText("Player themes unavailable: " + err.Error())
				return
			}
			selected := ""
			i := a.themePlayers.CurrentIndex()
			if i >= 0 && i < len(a.themeModel.rows) {
				selected = a.themeModel.rows[i].XUID
			}
			a.themeModel.rows = rows
			a.themeModel.PublishRowsReset()
			for i, p := range rows {
				if p.XUID == selected {
					a.themePlayers.SetCurrentIndex(i)
					break
				}
			}
			name := serverID
			if row, ok := a.serverByID(serverID); ok {
				name = row.Name
			}
			a.themeInfo.SetText(name + " — tick Dark Mode per player. Applies on next join.")
			a.themePlayers.SetEnabled(a.state.Connected)
		})
	}()
}
func (a *adminWindow) savePlayerTheme(server, xuid string, dark bool) error {
	if a.themeBusy || !a.state.Connected {
		return errors.New("wait for the current save or reconnect to the helper")
	}
	a.themeBusy = true
	a.themeSeq.Add(1)
	a.themePlayers.SetEnabled(false)
	a.themeInfo.SetText("Saving player theme… Applies on next join.")
	go func() {
		ctx, cancel := timeoutContext()
		defer cancel()
		err := a.client.Call(ctx, "players.theme.set", map[string]any{"server_id": server, "xuid": xuid, "dark": dark}, nil)
		a.sync(func() {
			a.themeBusy = false
			if err != nil {
				walk.MsgBox(a.mw, "Player theme", err.Error(), walk.MsgBoxIconError)
			}
			id := ""
			if row, ok := a.selectedServer(); ok {
				id = row.ID
			}
			a.refreshPlayerThemes(id)
		})
	}()
	return nil
}
