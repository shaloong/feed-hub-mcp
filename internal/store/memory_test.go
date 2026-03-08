package store

import (
	"testing"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

func TestMemoryStoreCRUD(t *testing.T) {
	store := NewMemoryStore()
	feed := model.Feed{ID: "feed-1", URL: "https://example.com/rss", Title: "Example", Enabled: true, CreatedAt: time.Now(), UpdatedAt: time.Now()}

	if _, err := store.AddFeed(feed); err != nil {
		t.Fatalf("add feed: %v", err)
	}

	got, err := store.GetFeed(feed.ID)
	if err != nil {
		t.Fatalf("get feed: %v", err)
	}
	if got.Title != "Example" {
		t.Fatalf("unexpected feed title: %s", got.Title)
	}

	feed.Title = "Updated"
	if _, err := store.UpdateFeed(feed); err != nil {
		t.Fatalf("update feed: %v", err)
	}

	feeds, meta, err := store.ListFeeds(1, 20)
	if err != nil || len(feeds) != 1 {
		t.Fatalf("list feeds: %v", err)
	}
	if meta.Total != 1 || meta.TotalPages != 1 {
		t.Fatalf("unexpected pagination: %+v", meta)
	}

	items := []model.FeedItem{{ID: "i1", FeedID: feed.ID, Title: "Item"}}
	if added, err := store.UpsertItems(feed.ID, items); err != nil || added != 1 {
		t.Fatalf("upsert items: %v", err)
	}

	stored, err := store.ListItems(feed.ID)
	if err != nil || len(stored) != 1 {
		t.Fatalf("list items: %v", err)
	}

	queried, qMeta, err := store.QueryItems(feed.ID, 1, 10, model.FilterParams{Keywords: []string{"item"}})
	if err != nil || len(queried) != 1 {
		t.Fatalf("query items: %v", err)
	}
	if qMeta.Total != 1 {
		t.Fatalf("unexpected query pagination: %+v", qMeta)
	}

	if err := store.DeleteFeed(feed.ID); err != nil {
		t.Fatalf("delete feed: %v", err)
	}
}
