package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
)

var availabilityMu sync.Mutex

// SetServerDisabled replaces only the selected world's availability setting.
// A legacy configuration without an explicit ID is keyed by its name.
func SetServerDisabled(path, id string, disabled bool) error {
	availabilityMu.Lock()
	defer availabilityMu.Unlock()
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc map[string]json.RawMessage
	if err = json.Unmarshal(b, &doc); err != nil {
		return err
	}
	var rows []json.RawMessage
	if err = json.Unmarshal(doc["servers"], &rows); err != nil {
		return err
	}
	index := -1
	for i, row := range rows {
		var server Server
		if err = json.Unmarshal(row, &server); err != nil {
			return err
		}
		if server.EffectiveID() == id && id != "" {
			if index >= 0 {
				return errors.New("ambiguous server ID")
			}
			index = i
		}
	}
	if index < 0 {
		return fmt.Errorf("unknown server %q", id)
	}
	var target map[string]json.RawMessage
	if err = json.Unmarshal(rows[index], &target); err != nil {
		return err
	}
	if disabled {
		target["disabled"] = json.RawMessage("true")
	} else {
		delete(target, "disabled")
	}
	rows[index], err = json.Marshal(target)
	if err != nil {
		return err
	}
	doc["servers"], err = json.Marshal(rows)
	if err != nil {
		return err
	}
	b, err = json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".world-config-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(append(b, '\n')); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), path)
}
