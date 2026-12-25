package proxy

import (
	"nethernet-multi-server/internal/config"
	"testing"
	"time"
)

func TestWorldPackDeliveryKeepsConservativeFallback(t *testing.T) {
	for _, ms := range []int{0, -2, 1, 99, 1001} {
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

func TestPackDeliveryChunkSizesAreBoundedAndIndependent(t *testing.T) {
	for _, kb := range []int{0, -1, 1, 129, 1024} {
		d := resourcePackDelivery(config.Server{ResourcePackChunkSizeKiB: kb})
		if d.ChunkSize != 128*1024 || d.ChunkSendDelay != 200*time.Millisecond {
			t.Fatalf("unsafe/legacy %d: %+v", kb, d)
		}
	}
	for _, kb := range []int{128, 256, 512} {
		d := resourcePackDelivery(config.Server{ResourcePackChunkSizeKiB: kb, ResourcePackChunkDelayMS: 100})
		if d.ChunkSize != uint32(kb*1024) || d.ChunkSendDelay != 100*time.Millisecond {
			t.Fatal(d)
		}
	}
}

func TestExplicitUnpacedDeliveryRetainsDefaultChunkSize(t *testing.T) {
	d := resourcePackDelivery(config.Server{ResourcePackChunkDelayMS: -1})
	if d.ChunkSendDelay >= 0 || d.ChunkSize != 128*1024 {
		t.Fatalf("unpaced trial altered chunk size or retained delay: %+v", d)
	}
}
