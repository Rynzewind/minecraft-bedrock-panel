package proxy

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"nethernet-multi-server/internal/config"
	"time"
)

// Keep packet size, client-driven requests and conservative defaults intact.
// Faster pacing is opt-in per world so it can be tested without changing others.
func resourcePackDelivery(server config.Server) minecraft.ResourcePackDeliveryConfig {
	delay := minecraft.DefaultResourcePackChunkSendDelay
	if ms := server.ResourcePackChunkDelayMS; ms >= 100 && ms <= 1000 {
		delay = time.Duration(ms) * time.Millisecond
	}
	return minecraft.ResourcePackDeliveryConfig{ChunkSize: minecraft.DefaultResourcePackChunkSize, ChunkSendDelay: delay}
}
