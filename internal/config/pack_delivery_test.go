package config

import "testing"

func TestPackDeliveryDelayBounds(t *testing.T) {
	for _, ms := range []int{-1, 0, 100, 200, 1000} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkDelayMS = ms
		if err := c.Validate(); err != nil {
			t.Fatalf("valid %d: %v", ms, err)
		}
	}
	for _, ms := range []int{-2, 1, 99, 1001} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkDelayMS = ms
		if err := c.Validate(); err == nil {
			t.Fatalf("unsafe pacing %d accepted", ms)
		}
	}
}

func TestPackChunkSizeBounds(t *testing.T) {
	for _, kb := range []int{0, 128, 256, 512} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkSizeKiB = kb
		if err := c.Validate(); err != nil {
			t.Fatalf("valid chunk %d: %v", kb, err)
		}
	}
	for _, kb := range []int{-1, 1, 127, 129, 1024, 1048576} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkSizeKiB = kb
		if err := c.Validate(); err == nil {
			t.Fatalf("unsafe chunk size %d accepted", kb)
		}
	}
}
func TestFrontendPackReuseDefaultsOff(t *testing.T) {
	c := validConfig()
	if c.Servers[0].ReuseFrontendResourcePacks {
		t.Fatal("reuse must default off")
	}
	c.Servers[0].ReuseFrontendResourcePacks = true
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
}
