// Package playerthemes holds next-join preferences. Authenticated listener callbacks and the existing authenticated player
// registry may register identities; admin requests cannot supply a gamertag.
package playerthemes

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
)

type Player struct {
	XUID     string `json:"xuid"`
	Gamertag string `json:"gamertag"`
	Dark     bool   `json:"dark"`
}
type disk struct {
	Version  int                          `json:"version"`
	Worlds   map[string]map[string]Player `json:"worlds"`
	Migrated map[string]bool              `json:"migrated"`
}
type Store struct {
	mu      sync.RWMutex
	path    string
	servers map[string]bool
	data    disk
}

// ValidXUID checks the canonical numeric format; it is not proof of Xbox authentication.
func ValidXUID(id string) bool {
	n, e := strconv.ParseUint(id, 10, 64)
	return e == nil && n > 0 && strconv.FormatUint(n, 10) == id
}
func Open(path string, servers []string) (*Store, error) {
	s := &Store{path: path, servers: map[string]bool{}, data: disk{Version: 1, Worlds: map[string]map[string]Player{}, Migrated: map[string]bool{}}}
	for _, id := range servers {
		s.servers[id] = true
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err = json.Unmarshal(b, &s.data); err != nil {
		return nil, err
	}
	if s.data.Version != 1 || s.data.Worlds == nil || s.data.Migrated == nil {
		return nil, errors.New("unsupported player theme settings")
	}
	for _, players := range s.data.Worlds {
		for id, p := range players {
			if !ValidXUID(id) || p.XUID != id {
				return nil, errors.New("invalid saved player identity")
			}
		}
	}
	return s, nil
}
func (s *Store) PackPath() string { return filepath.Join(filepath.Dir(s.path), "DarkModeTheme.mcpack") }
func (s *Store) Dark(server, id string) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.servers[server] && ValidXUID(id) && s.data.Worlds[server][id].Dark
}
func (s *Store) List(server string) []Player {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := []Player{}
	for _, p := range s.data.Worlds[server] {
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Gamertag), strings.ToLower(out[j].Gamertag)
		if a == b {
			return out[i].XUID < out[j].XUID
		}
		return a < b
	})
	return out
}
func (s *Store) KnownServer(id string) bool { return s.servers[id] }
func (s *Store) clone() disk {
	d := disk{Version: 1, Worlds: map[string]map[string]Player{}, Migrated: map[string]bool{}}
	for id, ps := range s.data.Worlds {
		d.Worlds[id] = map[string]Player{}
		for x, p := range ps {
			d.Worlds[id][x] = p
		}
	}
	for id, b := range s.data.Migrated {
		d.Migrated[id] = b
	}
	return d
}
func (s *Store) save(d disk) error {
	b, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(s.path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(s.path+".tmp", os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(b)
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	if err = os.Rename(s.path+".tmp", s.path); err != nil {
		return err
	}
	s.data = d
	return nil
}
func (s *Store) Observe(server, id, gamertag string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.servers[server] || !ValidXUID(id) || strings.TrimSpace(gamertag) == "" {
		return errors.New("verified player identity and known server required")
	}
	p, known := s.data.Worlds[server][id]
	if known && p.Gamertag == gamertag {
		return nil
	}
	d := s.clone()
	if d.Worlds[server] == nil {
		d.Worlds[server] = map[string]Player{}
	}
	p.XUID = id
	p.Gamertag = gamertag
	d.Worlds[server][id] = p
	return s.save(d)
}
func (s *Store) Set(server, id string, dark bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, ok := s.data.Worlds[server][id]
	if !s.servers[server] || !ValidXUID(id) || !ok {
		return errors.New("select a player identified by an authenticated join")
	}
	if p.Dark == dark {
		return nil
	}
	d := s.clone()
	p.Dark = dark
	d.Worlds[server][id] = p
	return s.save(d)
}

// Migrate commits all opt-ins and a one-time marker before retiring the source.
// An existing explicit setting wins, including Light. A failed save never retires
// the source, and restarting never re-enables a subsequently disabled opt-in.
func (s *Store) Migrate(server, path string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.servers[server] {
		return errors.New("unknown server")
	}
	if s.data.Migrated[server] {
		return nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	ids := []string{}
	for _, line := range strings.Split(strings.TrimPrefix(string(b), "\ufeff"), "\n") {
		line = strings.SplitN(line, "#", 2)[0]
		for _, id := range strings.Fields(line) {
			if !ValidXUID(id) {
				return fmt.Errorf("invalid identity in legacy theme list")
			}
			ids = append(ids, id)
		}
	}
	d := s.clone()
	if d.Worlds[server] == nil {
		d.Worlds[server] = map[string]Player{}
	}
	for _, id := range ids {
		if _, ok := d.Worlds[server][id]; !ok {
			d.Worlds[server][id] = Player{XUID: id, Dark: true}
		}
	}
	d.Migrated[server] = true
	if err = s.save(d); err != nil {
		return err
	}
	return os.Rename(path, path+".migrated")
}
