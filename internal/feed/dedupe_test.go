package feed

import (
	"testing"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

func TestDedupeItems(t *testing.T) {
	items := []model.FeedItem{
		{ID: "1", Title: "A"},
		{ID: "1", Title: "A-dup"},
		{ID: "2", Title: "B"},
	}

	deduped := DedupeItems(items)
	if len(deduped) != 2 {
		t.Fatalf("expected 2 items, got %d", len(deduped))
	}
	if deduped[0].ID != "1" || deduped[1].ID != "2" {
		t.Fatalf("unexpected order: %+v", deduped)
	}
}
