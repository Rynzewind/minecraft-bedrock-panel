package service

import (
	"bytes"
	"encoding/json"
	"io"
	"nethernet-multi-server/internal/playerthemes"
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
		return c.playerThemes.List(p.ServerID), nil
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
	if err := c.playerThemes.Set(p.ServerID, p.XUID, *p.Dark); err != nil {
		return nil, coded{"invalid_request", err.Error()}
	}
	return map[string]string{"message": "Applies on next join"}, nil
}
