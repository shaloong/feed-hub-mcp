package feed

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
	"github.com/shaloong/feed-hub-mcp/internal/store"
	"go.uber.org/zap"
)

func TestFetchFeedConditionalRequest(t *testing.T) {
	const etagValue = "\"v1\""

	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Header.Get("If-None-Match") == etagValue {
			w.WriteHeader(http.StatusNotModified)
			return
		}
		w.Header().Set("ETag", etagValue)
		_, _ = fmt.Fprint(w, sampleRSS("item-1", "Go News"))
	}))
	defer server.Close()

	st := store.NewMemoryStore()
	feed := model.Feed{
		ID:        "feed-1",
		URL:       server.URL,
		Title:     "Test Feed",
		Enabled:   true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if _, err := st.AddFeed(feed); err != nil {
		t.Fatalf("add feed: %v", err)
	}

	svc := NewServiceWithConfig(st, zap.NewNop(), Config{
		HTTPTimeout:      2 * time.Second,
		RetryMax:         1,
		GlobalRPS:        -1,
		HostRPS:          -1,
		HostLimiterTTL:   1 * time.Minute,
		MaxHostLimiters:  128,
		MaxResponseBytes: 1 << 20,
	})

	opts := FetchOptions{Refresh: true, Dedup: false, Page: 1, PageSize: 10}
	first, err := svc.FetchFeed(context.Background(), feed.ID, opts)
	if err != nil {
		t.Fatalf("first fetch: %v", err)
	}
	if first.Stats.Fetched != 1 || first.Stats.Added != 1 {
		t.Fatalf("unexpected first stats: %+v", first.Stats)
	}

	second, err := svc.FetchFeed(context.Background(), feed.ID, opts)
	if err != nil {
		t.Fatalf("second fetch: %v", err)
	}
	if second.Stats.Fetched != 0 || second.Stats.Added != 0 {
		t.Fatalf("unexpected second stats: %+v", second.Stats)
	}
	if second.Stats.Total != 1 || second.Stats.Returned != 1 {
		t.Fatalf("unexpected second totals: %+v", second.Stats)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 requests, got %d", requests.Load())
	}
}

func TestFetchFeedRetriesOnServerErrors(t *testing.T) {
	var attempts atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		current := attempts.Add(1)
		if current < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		_, _ = fmt.Fprint(w, sampleRSS("item-retry", "Retry Success"))
	}))
	defer server.Close()

	st := store.NewMemoryStore()
	feed := model.Feed{
		ID:        "feed-retry",
		URL:       server.URL,
		Title:     "Retry Feed",
		Enabled:   true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if _, err := st.AddFeed(feed); err != nil {
		t.Fatalf("add feed: %v", err)
	}

	svc := NewServiceWithConfig(st, zap.NewNop(), Config{
		HTTPTimeout:      2 * time.Second,
		RetryMax:         3,
		RetryBaseDelay:   1 * time.Millisecond,
		RetryMaxDelay:    2 * time.Millisecond,
		GlobalRPS:        -1,
		HostRPS:          -1,
		HostLimiterTTL:   1 * time.Minute,
		MaxHostLimiters:  128,
		MaxResponseBytes: 1 << 20,
	})

	result, err := svc.FetchFeed(context.Background(), feed.ID, FetchOptions{Refresh: true, Page: 1, PageSize: 10})
	if err != nil {
		t.Fatalf("fetch with retries: %v", err)
	}
	if result.Stats.Fetched != 1 || result.Stats.Added != 1 {
		t.Fatalf("unexpected stats: %+v", result.Stats)
	}
	if attempts.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts.Load())
	}
}

func TestFetchFeedResponseSizeLimit(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprint(w, strings.Repeat("A", 512))
	}))
	defer server.Close()

	st := store.NewMemoryStore()
	feed := model.Feed{
		ID:        "feed-size",
		URL:       server.URL,
		Title:     "Large Feed",
		Enabled:   true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if _, err := st.AddFeed(feed); err != nil {
		t.Fatalf("add feed: %v", err)
	}

	svc := NewServiceWithConfig(st, zap.NewNop(), Config{
		HTTPTimeout:      2 * time.Second,
		RetryMax:         1,
		GlobalRPS:        -1,
		HostRPS:          -1,
		HostLimiterTTL:   1 * time.Minute,
		MaxHostLimiters:  128,
		MaxResponseBytes: 64,
	})

	_, err := svc.FetchFeed(context.Background(), feed.ID, FetchOptions{Refresh: true, Page: 1, PageSize: 10})
	if err == nil || !strings.Contains(err.Error(), "response exceeds max size") {
		t.Fatalf("expected size limit error, got %v", err)
	}
}

func sampleRSS(guid, title string) string {
	return fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>Sample Feed</title>
    <item>
      <guid>%s</guid>
      <title>%s</title>
      <description>summary</description>
      <link>https://example.com/%s</link>
      <pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate>
    </item>
  </channel>
</rss>`, guid, title, guid)
}
