package config

import "testing"

func TestPackDeliveryDelayBounds(t *testing.T) {
	for _, ms := range []int{0, 100, 200, 1000} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkDelayMS = ms
		if err := c.Validate(); err != nil {
			t.Fatalf("valid %d: %v", ms, err)
		}
	}
	for _, ms := range []int{-1, 1, 99, 1001} {
		c := validConfig()
		c.Servers[0].ResourcePackChunkDelayMS = ms
		if err := c.Validate(); err == nil {
			t.Fatalf("unsafe pacing %d accepted", ms)
		}
	}
}
