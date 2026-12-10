package main

import (
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/contentpacks"
	"nethernet-multi-server/internal/supervisor"
	"reflect"
	"testing"
)

func TestConfiguredWorldControls(t *testing.T) {
	worlds := []config.Server{{ID: "alpha", Name: "Alpha"}, {ID: "bravo", Name: "Bravo"}, {ID: "test", Name: "Lab", Disabled: true}, {Name: "Legacy World"}}
	for _, count := range []int{1, 3, 4} {
		list := worlds[:count]
		if got := worldNames(list); len(got) != count || got[count-1] != list[count-1].Name {
			t.Fatalf("world labels: %v", got)
		}
		if got := worldIDAt(list, count-1); got != list[count-1].EffectiveID() {
			t.Fatalf("selected ID = %q", got)
		}
		if got := worldIDAt(list, -1); got != "" {
			t.Fatal("missing selection targets a world")
		}
	}
	rows := BuildPackRows([]contentpacks.InventoryItem{{Servers: map[string]contentpacks.AssignmentState{"Legacy World": {Enabled: true}}}})
	m := packTableModel{worlds: worlds, rows: rows}
	if got := []any{m.Value(0, 6), m.Value(0, 7)}; !reflect.DeepEqual(got, []any{"Disabled", "Enabled"}) {
		t.Fatalf("third/fourth assignments: %v", got)
	}
	row := BuildServerRow(supervisor.Status{ID: "test", State: supervisor.Stopped, Disabled: true, Pending: true})
	if row.CanStart || !row.Disabled || !row.CanApplyPacks || !row.CanToggle {
		t.Fatalf("disabled world actions: %+v", row)
	}
	if BuildServerRow(supervisor.Status{State: supervisor.Running, Players: 1}).CanToggle {
		t.Fatal("occupied world can be disabled")
	}
}
