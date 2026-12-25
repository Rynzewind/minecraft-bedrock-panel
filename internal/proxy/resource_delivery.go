package proxy

import (
	"github.com/sandertv/gophertunnel/minecraft"
	"nethernet-multi-server/internal/config"
	"time"
)

// Keep client-driven requests and conservative defaults intact.
// Faster pacing is opt-in per world so it can be tested without changing others.
func resourcePackDelivery(server config.Server) minecraft.ResourcePackDeliveryConfig {
	delay := minecraft.DefaultResourcePackChunkSendDelay
	if server.ResourcePackChunkDelayMS == -1 {
		delay = -time.Millisecond
	}
	if ms := server.ResourcePackChunkDelayMS; ms >= 100 && ms <= 1000 {
		delay = time.Duration(ms) * time.Millisecond
	}
	size := uint32(minecraft.DefaultResourcePackChunkSize)
	switch server.ResourcePackChunkSizeKiB {
	case 128, 256, 512:
		size = uint32(server.ResourcePackChunkSizeKiB) * 1024
	}
	return minecraft.ResourcePackDeliveryConfig{ChunkSize: size, ChunkSendDelay: delay}
}
