package proxy

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"
)

func TestTransportDiagnosticsSaveOnlyFixedWords(t *testing.T) {
	var b bytes.Buffer
	log := slog.New(slog.NewTextHandler(&b, &slog.HandlerOptions{Level: slog.LevelDebug}))
	l := (transportDiagnosticFactory{log}).NewLogger("sctp")
	l.Debugf("received abort: %s", "SECRET TOKEN 123456 SDP=PRIVATE")
	s := b.String()
	if !strings.Contains(s, "received abort") || strings.Contains(s, "SECRET") || strings.Contains(s, "123456") || strings.Contains(s, "PRIVATE") {
		t.Fatal("transport diagnostic redaction failed")
	}
}
