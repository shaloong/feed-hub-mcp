package store

import (
	"errors"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

var (
	ErrNotFound    = errors.New("not found")
	ErrDuplicate   = errors.New("duplicate")
	ErrInvalidID   = errors.New("invalid id")
	ErrInvalidURL  = errors.New("invalid url")
	ErrInvalidPath = errors.New("invalid path")
)

// FeedStore abstracts feed and item persistence.
type FeedStore interface {
	AddFeed(feed model.Feed) (model.Feed, error)
	UpdateFeed(feed model.Feed) (model.Feed, error)
	UpdateFeedMeta(id string, meta model.FeedMeta) (model.Feed, error)
	DeleteFeed(id string) error
	GetFeed(id string) (model.Feed, error)
	// ListFeeds returns paginated feeds.
	ListFeeds(page, pageSize int) ([]model.Feed, model.Pagination, error)
	UpsertItems(feedID string, items []model.FeedItem) (int, error)
	ListItems(feedID string) ([]model.FeedItem, error)
	// QueryItems returns paged feed items and total count using optional keyword filtering.
	// Regex filtering and dedup are handled at service layer when requested.
	QueryItems(feedID string, page, pageSize int, filter model.FilterParams) ([]model.FeedItem, model.Pagination, error)
}
