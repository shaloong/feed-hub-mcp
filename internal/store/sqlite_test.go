package store

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
	"go.uber.org/zap"
)

func TestSQLiteStoreQueryItemsPagination(t *testing.T) {
	t.Parallel()

	dbPath := filepath.Join(t.TempDir(), "feed-hub.db")
	st, err := NewSQLiteStore(dbPath, zap.NewNop())
	if err != nil {
		t.Fatalf("new sqlite store: %v", err)
	}
	defer func() {
		_ = st.Close()
	}()

	feed := model.Feed{
		ID:        "feed-1",
		URL:       "https://example.com/rss",
		Title:     "Example",
		Enabled:   true,
		CreatedAt: time.Now().UTC(),
		UpdatedAt: time.Now().UTC(),
	}
	if _, err := st.AddFeed(feed); err != nil {
		t.Fatalf("add feed: %v", err)
	}

	now := time.Now().UTC()
	items := []model.FeedItem{
		{ID: "1", FeedID: feed.ID, Title: "Go release", Summary: "go summary", PublishedAt: now.Add(-2 * time.Hour)},
		{ID: "2", FeedID: feed.ID, Title: "Rust release", Summary: "rust summary", PublishedAt: now.Add(-1 * time.Hour)},
		{ID: "3", FeedID: feed.ID, Title: "Go tooling", Summary: "go tools", PublishedAt: now},
	}
	if added, err := st.UpsertItems(feed.ID, items); err != nil || added != 3 {
		t.Fatalf("upsert items: added=%d err=%v", added, err)
	}

	page1, meta1, err := st.QueryItems(feed.ID, 1, 1, model.FilterParams{Keywords: []string{"go"}})
	if err != nil {
		t.Fatalf("query page1: %v", err)
	}
	if meta1.Total != 2 || meta1.TotalPages != 2 {
		t.Fatalf("unexpected page1 meta: %+v", meta1)
	}
	if len(page1) != 1 || page1[0].ID != "3" {
		t.Fatalf("unexpected page1 items: %+v", page1)
	}

	page2, meta2, err := st.QueryItems(feed.ID, 2, 1, model.FilterParams{Keywords: []string{"go"}})
	if err != nil {
		t.Fatalf("query page2: %v", err)
	}
	if meta2.Total != 2 || len(page2) != 1 || page2[0].ID != "1" {
		t.Fatalf("unexpected page2 result: meta=%+v items=%+v", meta2, page2)
	}
}
