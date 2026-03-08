package mcpserver

import (
	"testing"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

func TestDeref(t *testing.T) {
	if got := deref(nil); got != "" {
		t.Fatalf("expected empty string, got %q", got)
	}

	value := "hello"
	if got := deref(&value); got != "hello" {
		t.Fatalf("expected hello, got %q", got)
	}
}

func TestBuildAddFeed(t *testing.T) {
	title := "  hello  "
	input := FeedAddInput{
		URL:   "  https://example.com/rss  ",
		Title: &title,
		Tags:  []string{"go"},
	}

	built := buildAddFeed(input)
	if built.URL != "https://example.com/rss" {
		t.Fatalf("unexpected url: %q", built.URL)
	}
	if built.Title != "hello" {
		t.Fatalf("unexpected title: %q", built.Title)
	}
	if !built.Enabled {
		t.Fatal("expected enabled default true")
	}
}

func TestBuildFeedUpdate(t *testing.T) {
	url := "  https://example.com/new.xml  "
	title := "  new title  "
	enabled := false

	id, update := buildFeedUpdate(FeedUpdateInput{
		ID:      "  feed-1  ",
		URL:     &url,
		Title:   &title,
		Tags:    []string{"dev"},
		Enabled: &enabled,
	})

	if id != "feed-1" {
		t.Fatalf("unexpected id: %q", id)
	}
	if update.URL == nil || *update.URL != "https://example.com/new.xml" {
		t.Fatalf("unexpected url update: %+v", update.URL)
	}
	if update.Title == nil || *update.Title != "new title" {
		t.Fatalf("unexpected title update: %+v", update.Title)
	}
	if update.Enabled == nil || *update.Enabled {
		t.Fatalf("unexpected enabled update: %+v", update.Enabled)
	}
	if len(update.Tags) != 1 || update.Tags[0] != "dev" {
		t.Fatalf("unexpected tags: %+v", update.Tags)
	}
}

func TestBuildFetchOptions(t *testing.T) {
	id, opts := buildFetchOptions(FeedFetchInput{
		ID: "  feed-2  ",
		Filter: model.FilterParams{
			Keywords: []string{"go"},
		},
		Page:     2,
		PageSize: 30,
	})

	if id != "feed-2" {
		t.Fatalf("unexpected id: %q", id)
	}
	if !opts.Refresh || !opts.Dedup {
		t.Fatalf("expected refresh/dedup default true: %+v", opts)
	}
	if opts.Page != 2 || opts.PageSize != 30 {
		t.Fatalf("unexpected page options: %+v", opts)
	}
	if len(opts.Filter.Keywords) != 1 || opts.Filter.Keywords[0] != "go" {
		t.Fatalf("unexpected filter: %+v", opts.Filter)
	}

	refresh := false
	dedup := false
	_, explicit := buildFetchOptions(FeedFetchInput{Refresh: &refresh, Dedup: &dedup})
	if explicit.Refresh || explicit.Dedup {
		t.Fatalf("explicit false should be preserved: %+v", explicit)
	}
}
