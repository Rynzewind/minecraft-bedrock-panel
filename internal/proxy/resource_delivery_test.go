package proxy

import (
	"nethernet-multi-server/internal/config"
	"testing"
	"time"
)

func TestWorldPackDeliveryKeepsConservativeFallback(t *testing.T) {
	for _, ms := range []int{0, -1, 1, 99, 1001} {
		d := resourcePackDelivery(config.Server{ResourcePackChunkDelayMS: ms})
		if d.ChunkSize != 128*1024 || d.ChunkSendDelay != 200*time.Millisecond {
			t.Fatalf("unsafe or legacy %d: %+v", ms, d)
		}
	}
	fast := resourcePackDelivery(config.Server{ResourcePackChunkDelayMS: 100})
	slow := resourcePackDelivery(config.Server{})
	if fast.ChunkSize != slow.ChunkSize || fast.ChunkSendDelay != slow.ChunkSendDelay/2 {
		t.Fatal("test profile changes payload size or fails to halve pacing")
	}
}
