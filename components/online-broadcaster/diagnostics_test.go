package main

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
)

func TestDiagnosticLogNeverWritesMessagesOrAttributes(t *testing.T) {
	var b bytes.Buffer
	log := slog.New(diagnosticHandler{&b, &sync.Mutex{}})
	log.With("access_token", "SECRET").Error("read packet: incompatible protocol version SECRET", "err", errors.New("SECRET"))
	log.Info("transferred bedrock client", "xuid", "SECRET", "name", "SECRET")
	log.Error("unknown SECRET", "sdp", "SECRET")
	if strings.Contains(b.String(), "SECRET") || !strings.Contains(b.String(), "protocol_mismatch") || !strings.Contains(b.String(), "transfer_sent") {
		t.Fatal("diagnostic category/redaction failed")
	}
	_ = context.Background()
}
