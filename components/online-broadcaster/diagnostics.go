package main

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Only fixed categories cross this boundary. Upstream errors and SDP/login
// attributes may contain assertions, so neither messages nor attributes are saved.
type diagnosticHandler struct {
	out io.Writer
	mu  *sync.Mutex
}

func (h diagnosticHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h diagnosticHandler) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h diagnosticHandler) WithGroup(string) slog.Handler            { return h }
func (h diagnosticHandler) Handle(_ context.Context, r slog.Record) error {
	text := strings.ToLower(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		if r.Level >= slog.LevelWarn && (a.Key == "err" || a.Key == "error") {
			text += " " + strings.ToLower(fmt.Sprint(a.Value.Any()))
		}
		return true
	})
	stage := ""
	switch {
	case strings.Contains(text, "incompatible protocol") || strings.Contains(text, "unsupported protocol"):
		stage = "protocol_mismatch"
	case strings.Contains(text, "login timeout"):
		stage = "login_timeout"
	case text == "minecraft login authorized":
		stage = "login_authorized"
	case text == "minecraft login denied":
		stage = "login_denied"
	case text == "transferred bedrock client":
		stage = "transfer_sent"
	case strings.Contains(text, "start game before transfer"):
		stage = "start_game_failed"
	case strings.Contains(text, "flush transfer"):
		stage = "transfer_flush_failed"
	case strings.Contains(text, "transfer client"):
		stage = "transfer_failed"
	case r.Level >= slog.LevelWarn && strings.Contains(text, "resourcepack"):
		stage = "pack_handshake_failed"
	case r.Level >= slog.LevelWarn && (strings.Contains(text, "login") || strings.Contains(text, "authenticat") || strings.Contains(text, "jwt")):
		stage = "login_validation_failed"
	case r.Level >= slog.LevelWarn:
		stage = "connection_error"
	}
	if stage == "" {
		return nil
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := fmt.Fprintf(h.out, "%s %s\n", r.Time.UTC().Format("2006-01-02T15:04:05Z"), stage)
	return err
}
func workerDiagnosticLog(server string) *slog.Logger {
	output := io.Writer(io.Discard)
	if validID(server) {
		if executable, err := os.Executable(); err == nil {
			dir := filepath.Join(filepath.Dir(executable), "online", "diagnostics")
			if os.MkdirAll(dir, 0700) == nil {
				if file, err := os.OpenFile(filepath.Join(dir, server+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
					output = file
				}
			}
		}
	}
	return slog.New(diagnosticHandler{output, &sync.Mutex{}})
}
