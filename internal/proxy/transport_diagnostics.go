package proxy

import (
	"fmt"
	"github.com/pion/logging"
	"log/slog"
	"strings"
	"unicode"
)

type transportDiagnosticFactory struct{ log *slog.Logger }

func (f transportDiagnosticFactory) NewLogger(scope string) logging.LeveledLogger {
	switch scope {
	case "sctp", "dtls", "ice", "pc", "datachannel":
	default:
		scope = "other"
	}
	return transportDiagnosticLogger{f.log, scope}
}

type transportDiagnosticLogger struct {
	log   *slog.Logger
	scope string
}

func (l transportDiagnosticLogger) emit(s string) {
	s = strings.ToLower(s)
	if !strings.Contains(s, "abort") && !strings.Contains(s, "shutdown") && !strings.Contains(s, "clos") && !strings.Contains(s, "error") && !strings.Contains(s, "fail") {
		return
	}
	allowed := " received sent sending abort aborting shutdown closing closed association chunk error errors protocol violation unrecognized unexpected invalid unsupported eof timeout retransmission reset stream peer remote local user initiated t1 init cookie dtls sctp ice failed failure readloop writeloop exited stop context canceled heartbeat reconfiguration checksum integrity "
	words := []string{l.scope}
	seen := map[string]bool{}
	for _, w := range strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if !seen[w] && strings.Contains(allowed, " "+w+" ") {
			words = append(words, w)
			seen[w] = true
		}
	}
	l.log.Debug("transport library event", "error", strings.Join(words, " "))
}
func (l transportDiagnosticLogger) Trace(s string)            { l.emit(s) }
func (l transportDiagnosticLogger) Debug(s string)            { l.emit(s) }
func (l transportDiagnosticLogger) Info(s string)             { l.emit(s) }
func (l transportDiagnosticLogger) Warn(s string)             { l.emit(s) }
func (l transportDiagnosticLogger) Error(s string)            { l.emit(s) }
func (l transportDiagnosticLogger) Tracef(f string, a ...any) { l.emit(fmt.Sprintf(f, a...)) }
func (l transportDiagnosticLogger) Debugf(f string, a ...any) { l.emit(fmt.Sprintf(f, a...)) }
func (l transportDiagnosticLogger) Infof(f string, a ...any)  { l.emit(fmt.Sprintf(f, a...)) }
func (l transportDiagnosticLogger) Warnf(f string, a ...any)  { l.emit(fmt.Sprintf(f, a...)) }
func (l transportDiagnosticLogger) Errorf(f string, a ...any) { l.emit(fmt.Sprintf(f, a...)) }
