package model

import "time"

// Feed represents a subscribed RSS/Atom/JSON feed source.
type Feed struct {
	ID        string    `json:"id"`
	URL       string    `json:"url"`
	Title     string    `json:"title"`
	Tags      []string  `json:"tags"`
	Enabled   bool      `json:"enabled"`
	ETag      string    `json:"etag"`
	LastModified string `json:"last_modified"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// FeedItem is a normalized item from a feed.
type FeedItem struct {
	ID          string    `json:"id"`
	FeedID      string    `json:"feed_id"`
	Title       string    `json:"title"`
	Link        string    `json:"link"`
	Summary     string    `json:"summary"`
	Content     string    `json:"content"`
	PublishedAt time.Time `json:"published_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	GUID        string    `json:"guid"`
	Authors     []string  `json:"authors"`
	Categories  []string  `json:"categories"`
}

// FilterParams defines filtering rules for items.
type FilterParams struct {
	Keywords []string `json:"keywords,omitempty" jsonschema:"Case-insensitive keywords to match against title/summary/content"`
	Regex    string   `json:"regex,omitempty" jsonschema:"Regular expression to match against title/summary/content"`
	MatchAll bool     `json:"match_all,omitempty" jsonschema:"If true, require all keywords and regex to match"`
}

// Pagination contains paging information.
type Pagination struct {
	Page       int `json:"page"`
	PageSize   int `json:"page_size"`
	Total      int `json:"total"`
	TotalPages int `json:"total_pages"`
}

// FetchStats captures fetch result statistics.
type FetchStats struct {
	Fetched int `json:"fetched"`
	Added   int `json:"added"`
	Total   int `json:"total"`
	Returned int `json:"returned"`
}

// FeedMeta holds HTTP cache metadata for a feed.
type FeedMeta struct {
	ETag         string `json:"etag"`
	LastModified string `json:"last_modified"`
}

// FeedFetchResult is returned by a fetch/list operation.
type FeedFetchResult struct {
	Feed       Feed        `json:"feed"`
	Items      []FeedItem  `json:"items"`
	Pagination Pagination  `json:"pagination"`
	Stats      FetchStats  `json:"stats"`
}
