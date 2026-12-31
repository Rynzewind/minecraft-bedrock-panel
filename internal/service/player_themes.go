package service

import (
	"bytes"
	"encoding/json"
	"io"
	"nethernet-multi-server/internal/playerthemes"
	"sort"
	"strings"
)

func (c *Controller) SetPlayerThemes(s *playerthemes.Store, validate func() error) {
	c.playerThemes = s
	c.validateTheme = validate
}
func (c *Controller) handlePlayerThemes(method string, raw json.RawMessage) (any, error) {
	if c.playerThemes == nil {
		return nil, coded{"not_found", "Player themes are not configured."}
	}
	var p struct {
		ServerID string `json:"server_id"`
		XUID     string `json:"xuid"`
		Dark     *bool  `json:"dark"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&p); err != nil {
		return nil, coded{"invalid_request", err.Error()}
	}
	if err := dec.Decode(new(any)); err != io.EOF {
		return nil, coded{"invalid_request", "Unexpected trailing request data."}
	}
	if !c.playerThemes.KnownServer(p.ServerID) {
		return nil, coded{"not_found", "Select a configured server."}
	}
	if method == "players.theme.list" {
		return c.themePlayerRows(p.ServerID), nil
	}
	if method != "players.theme.set" {
		return nil, coded{"not_found", "Unknown player theme operation."}
	}
	if p.Dark == nil {
		return nil, coded{"invalid_request", "Choose Dark or Light explicitly."}
	}
	if *p.Dark && c.validateTheme != nil {
		if err := c.validateTheme(); err != nil {
			return nil, coded{"theme_unavailable", "Dark Mode pack is unavailable: " + err.Error()}
		}
	}
	// Existing mappings were learned from authenticated joins. Seed an offline
	// player's world entry from that registry, never from request-supplied names
	// or from the helper/broadcaster account pool.
	if c.manager != nil {
		for _, known := range c.manager.Snapshot().Players {
			if known.ConsoleXUID == p.XUID && playerthemes.ValidXUID(known.ConsoleXUID) && strings.TrimSpace(known.ConsoleGamertag) != "" {
				if err := c.playerThemes.Observe(p.ServerID, known.ConsoleXUID, known.ConsoleGamertag); err != nil {
					return nil, coded{"save_failed", err.Error()}
				}
				break
			}
		}
	}
	if err := c.playerThemes.Set(p.ServerID, p.XUID, *p.Dark); err != nil {
		return nil, coded{"invalid_request", err.Error()}
	}
	return map[string]string{"message": "Applies on next join"}, nil
}

// Listing is read-only: every previously authenticated player is available in
// each world with Light as the default, while existing per-world opt-ins win.
func (c *Controller) themePlayerRows(server string) []playerthemes.Player {
	byXUID := map[string]playerthemes.Player{}
	for _, player := range c.playerThemes.List(server) {
		byXUID[player.XUID] = player
	}
	if c.manager != nil {
		for _, known := range c.manager.Snapshot().Players {
			if !playerthemes.ValidXUID(known.ConsoleXUID) || strings.TrimSpace(known.ConsoleGamertag) == "" {
				continue
			}
			player := byXUID[known.ConsoleXUID]
			player.XUID, player.Gamertag = known.ConsoleXUID, known.ConsoleGamertag
			byXUID[player.XUID] = player
		}
	}
	rows := make([]playerthemes.Player, 0, len(byXUID))
	for _, player := range byXUID {
		rows = append(rows, player)
	}
	sort.Slice(rows, func(i, j int) bool {
		a, b := strings.ToLower(rows[i].Gamertag), strings.ToLower(rows[j].Gamertag)
		if a == b {
			return rows[i].XUID < rows[j].XUID
		}
		return a < b
	})
	return rows
}
