package proxy

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

// ConnectionDiagnosticsLogger saves categories and source locations only.
// Raw messages, attributes, tokens, player identities and SDP are never saved.
func ConnectionDiagnosticsLogger(parent *slog.Logger, path string) *slog.Logger {
	return slog.New(connectionDiagnosticHandler{parent.Handler(), path})
}

type connectionDiagnosticHandler struct {
	parent slog.Handler
	path   string
}

func (h connectionDiagnosticHandler) Enabled(context.Context, slog.Level) bool { return true }
func (h connectionDiagnosticHandler) WithAttrs(a []slog.Attr) slog.Handler {
	return connectionDiagnosticHandler{h.parent.WithAttrs(a), h.path}
}
func (h connectionDiagnosticHandler) WithGroup(g string) slog.Handler {
	return connectionDiagnosticHandler{h.parent.WithGroup(g), h.path}
}
func (h connectionDiagnosticHandler) Handle(ctx context.Context, r slog.Record) error {
	text := strings.ToLower(r.Message)
	r.Attrs(func(a slog.Attr) bool {
		if a.Key == "error" || a.Key == "err" || a.Key == "cause" {
			text += " " + strings.ToLower(fmt.Sprint(a.Value.Any()))
		}
		return true
	})
	stage := ""
	numeric := ""
	r.Attrs(func(a slog.Attr) bool {
		if (a.Key == "disconnect_reason" || a.Key == "pack_response") && (a.Value.Kind() == slog.KindInt64 || a.Value.Kind() == slog.KindUint64) {
			numeric += fmt.Sprintf(" %s=%s", a.Key, a.Value.String())
		}
		return true
	})
	switch {
	case r.Message == "backend login starting":
		stage = "backend_login_start"
	case r.Message == "backend connected":
		stage = "backend_login_complete"
	case r.Message == "backend resource pack reused from frontend":
		stage = "backend_pack_reuse"
	case r.Message == "backend resource pack download required":
		stage = "backend_pack_download"
	case r.Message == "frontend spawn completed":
		stage = "frontend_spawn_complete"
	case r.Message == "backend spawn completed":
		stage = "backend_spawn_complete"
	case r.Message == "Minecraft relay started":
		stage = "world_relay_ready"
	case r.Message == "transport library event":
		stage = "transport_library"
	case r.Message == "connection is closing with a cause":
		stage = "transport_closing"
	case r.Message == "client disconnect received":
		stage = "client_disconnect"
	case r.Message == "resource pack response received":
		stage = "pack_response"
	case strings.Contains(text, "sctp") || strings.Contains(text, "ice connection state"):
		stage = "transport_state"
	case strings.Contains(text, "gateway http discovery"):
		stage = "http_discovery"
	case strings.Contains(text, "gateway http negotiation"):
		stage = "http_negotiation"
	case strings.Contains(text, "resource packs prepared"):
		stage = "packs_prepared"
	case strings.Contains(text, "connection accepted") || strings.Contains(text, "client connected"):
		stage = "minecraft_login_complete"
	case strings.Contains(text, "incompatible protocol"):
		stage = "protocol_mismatch"
	case strings.Contains(text, "public key") || strings.Contains(text, "identity key"):
		stage = "identity_key_error"
	case strings.Contains(text, "signature"):
		stage = "signature_error"
	case strings.Contains(text, "issuer") || strings.Contains(text, "audience"):
		stage = "identity_issuer_error"
	case strings.Contains(text, "expired"):
		stage = "identity_expired"
	case strings.Contains(text, "decode") || strings.Contains(text, "unexpected packet"):
		stage = "packet_decode_error"
	case strings.Contains(text, "deadline") || strings.Contains(text, "timed out"):
		stage = "connection_timeout"
	case r.Level >= slog.LevelWarn && strings.Contains(text, "login"):
		stage = "login_error"
	case r.Level >= slog.LevelWarn && strings.Contains(text, "authenticat"):
		stage = "authentication_error"
	case r.Level >= slog.LevelWarn:
		stage = "connection_error"
	}
	if stage != "" && os.MkdirAll(filepath.Dir(h.path), 0700) == nil {
		if file, err := os.OpenFile(h.path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600); err == nil {
			source := "unknown"
			if fn := runtime.FuncForPC(r.PC); fn != nil {
				p, line := fn.FileLine(r.PC)
				source = fmt.Sprintf("%s:%d", filepath.Base(p), line)
			}
			allowed := map[string]bool{}
			for _, word := range strings.Fields("received sent sending abort aborting shutdown closing association chunk errors violation unrecognized unsupported initiated t init cookie readloop writeloop exited heartbeat reconfiguration integrity context remote peer notified failure ice dtls transport unrecoverable state reliable unreliable channel channels segment retransmission abort association only received send handshake unexpected connection closed read write request resource packs pack client server refused unknown invalid uuid version not found lookup too many bytes length compression inflate zlib snappy feature before after logged in login decode crypto checksum mismatch profile sctp end eof canceled cancelled timeout encrypted auth public key verify token chain message registry wrong network batch packet during cache data response status complete resourceresponse resourcepackclientresponse resourcepacksinfo resourcepackstack resourcepackdatainfo chunk chunkindex offset identifier failed error cannot unable loginerror") {
				allowed[word] = true
			}
			words := []string{}
			seen := map[string]bool{}
			for _, word := range strings.FieldsFunc(text, func(r rune) bool { return !unicode.IsLetter(r) }) {
				if allowed[word] && !seen[word] {
					words = append(words, word)
					seen[word] = true
				}
			}
			_, _ = fmt.Fprintf(file, "%s %s %s keywords=%s%s\n", r.Time.UTC().Format("2006-01-02T15:04:05Z"), stage, source, strings.Join(words, ","), numeric)
			_ = file.Close()
		}
	}
	if h.parent.Enabled(ctx, r.Level) {
		return h.parent.Handle(ctx, r)
	}
	return nil
}
