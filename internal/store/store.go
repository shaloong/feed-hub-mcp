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
	// ListFeeds now returns a paginated result. This is a breaking change
	// but provides DB-side pagination for scalability.
	ListFeeds(page, pageSize int) ([]model.Feed, model.Pagination, error)
	UpsertItems(feedID string, items []model.FeedItem) (int, error)
	ListItems(feedID string) ([]model.FeedItem, error)
}
