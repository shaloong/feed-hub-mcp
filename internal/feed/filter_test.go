package feed

import (
	"testing"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

func TestFilterItemsKeywords(t *testing.T) {
	items := []model.FeedItem{
		{ID: "1", Title: "Go news"},
		{ID: "2", Title: "Rust news"},
		{ID: "3", Title: "Go tips"},
	}

	filtered, err := FilterItems(items, model.FilterParams{Keywords: []string{"go"}})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(filtered) != 2 {
		t.Fatalf("expected 2 items, got %d", len(filtered))
	}

	filtered, err = FilterItems(items, model.FilterParams{Keywords: []string{"go", "news"}, MatchAll: true})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(filtered) != 1 || filtered[0].ID != "1" {
		t.Fatalf("expected only item 1, got %+v", filtered)
	}
}

func TestFilterItemsRegex(t *testing.T) {
	items := []model.FeedItem{{ID: "1", Title: "Rust news"}}

	filtered, err := FilterItems(items, model.FilterParams{Regex: "(?i)rust"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(filtered) != 1 {
		t.Fatalf("expected 1 item, got %d", len(filtered))
	}
}

func TestFilterItemsInvalidRegex(t *testing.T) {
	_, err := FilterItems(nil, model.FilterParams{Regex: "["})
	if err == nil {
		t.Fatal("expected error for invalid regex")
	}
}
