package proxy

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectionDiagnosticsNeverSavesRawMessagesOrAttributes(t *testing.T) {
	path := filepath.Join(t.TempDir(), "diagnostics", "connections.log")
	log := ConnectionDiagnosticsLogger(slog.New(slog.NewTextHandler(io.Discard, nil)), path)
	log.With("access_token", "SECRET").Error("PRIVATE login problem", "error", errors.New("SECRET invalid public key"))
	log.Info("gateway HTTP negotiation", "sdp", "SECRET")
	log.Debug("connection is closing with a cause", "cause", errors.New("SECRET SCTP transport closed"))
	log.Debug("client disconnect received", "disconnect_reason", int32(32), "access_token", "SECRET")
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "SECRET") || strings.Contains(string(b), "PRIVATE") || !strings.Contains(string(b), "identity_key_error") || !strings.Contains(string(b), "http_negotiation") {
		t.Fatal("diagnostic redaction/categories failed")
	}
}
