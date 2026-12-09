package proxy

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"testing"
)

func TestSupportsConsole2670(t *testing.T) {
	if protocol.CurrentProtocol != 2259 {
		t.Fatalf("26.70 requires protocol 2259; got %d", protocol.CurrentProtocol)
	}
}
