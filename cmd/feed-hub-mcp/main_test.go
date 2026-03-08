package main

import (
	"testing"
	"time"
)

func TestLoadFeedConfigFromEnv(t *testing.T) {
	t.Setenv("FEED_HUB_HTTP_TIMEOUT", "3s")
	t.Setenv("FEED_HUB_USER_AGENT", "FeedHubTest/1.0")
	t.Setenv("FEED_HUB_MAX_RESPONSE_BYTES", "2048")
	t.Setenv("FEED_HUB_RETRY_MAX", "5")
	t.Setenv("FEED_HUB_RETRY_BASE_DELAY", "200ms")
	t.Setenv("FEED_HUB_RETRY_MAX_DELAY", "2s")
	t.Setenv("FEED_HUB_GLOBAL_RPS", "12")
	t.Setenv("FEED_HUB_GLOBAL_BURST", "13")
	t.Setenv("FEED_HUB_HOST_RPS", "4")
	t.Setenv("FEED_HUB_HOST_BURST", "6")
	t.Setenv("FEED_HUB_HOST_LIMITER_TTL", "10m")
	t.Setenv("FEED_HUB_MAX_HOST_LIMITERS", "256")

	cfg := loadFeedConfig()
	if cfg.HTTPTimeout != 3*time.Second {
		t.Fatalf("unexpected timeout: %v", cfg.HTTPTimeout)
	}
	if cfg.UserAgent != "FeedHubTest/1.0" {
		t.Fatalf("unexpected user agent: %s", cfg.UserAgent)
	}
	if cfg.MaxResponseBytes != 2048 {
		t.Fatalf("unexpected max response: %d", cfg.MaxResponseBytes)
	}
	if cfg.RetryMax != 5 || cfg.GlobalBurst != 13 || cfg.HostBurst != 6 {
		t.Fatalf("unexpected integer config: %+v", cfg)
	}
	if cfg.RetryBaseDelay != 200*time.Millisecond || cfg.RetryMaxDelay != 2*time.Second {
		t.Fatalf("unexpected retry delays: %+v", cfg)
	}
	if cfg.GlobalRPS != 12 || cfg.HostRPS != 4 {
		t.Fatalf("unexpected rps config: %+v", cfg)
	}
	if cfg.HostLimiterTTL != 10*time.Minute || cfg.MaxHostLimiters != 256 {
		t.Fatalf("unexpected host limiter config: %+v", cfg)
	}
}
