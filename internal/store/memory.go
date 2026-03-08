package store

import (
	"sort"
	"sync"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

// MemoryStore is an in-memory implementation of FeedStore.
type MemoryStore struct {
	mu    sync.RWMutex
	feeds map[string]model.Feed
	items map[string]map[string]model.FeedItem
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		feeds: make(map[string]model.Feed),
		items: make(map[string]map[string]model.FeedItem),
	}
}

func (s *MemoryStore) AddFeed(feed model.Feed) (model.Feed, error) {
	if feed.ID == "" {
		return model.Feed{}, ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.feeds[feed.ID]; exists {
		return model.Feed{}, ErrDuplicate
	}

	s.feeds[feed.ID] = feed
	if _, ok := s.items[feed.ID]; !ok {
		s.items[feed.ID] = make(map[string]model.FeedItem)
	}

	return feed, nil
}

func (s *MemoryStore) UpdateFeed(feed model.Feed) (model.Feed, error) {
	if feed.ID == "" {
		return model.Feed{}, ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.feeds[feed.ID]; !exists {
		return model.Feed{}, ErrNotFound
	}

	s.feeds[feed.ID] = feed
	if _, ok := s.items[feed.ID]; !ok {
		s.items[feed.ID] = make(map[string]model.FeedItem)
	}

	return feed, nil
}

func (s *MemoryStore) UpdateFeedMeta(id string, meta model.FeedMeta) (model.Feed, error) {
	if id == "" {
		return model.Feed{}, ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	feed, exists := s.feeds[id]
	if !exists {
		return model.Feed{}, ErrNotFound
	}

	if meta.ETag != "" {
		feed.ETag = meta.ETag
	}
	if meta.LastModified != "" {
		feed.LastModified = meta.LastModified
	}
	feed.UpdatedAt = time.Now().UTC()
	s.feeds[id] = feed

	return feed, nil
}

func (s *MemoryStore) DeleteFeed(id string) error {
	if id == "" {
		return ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.feeds[id]; !exists {
		return ErrNotFound
	}

	delete(s.feeds, id)
	delete(s.items, id)
	return nil
}

func (s *MemoryStore) GetFeed(id string) (model.Feed, error) {
	if id == "" {
		return model.Feed{}, ErrInvalidID
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	feed, exists := s.feeds[id]
	if !exists {
		return model.Feed{}, ErrNotFound
	}

	return feed, nil
}

func (s *MemoryStore) ListFeeds() ([]model.Feed, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	feeds := make([]model.Feed, 0, len(s.feeds))
	for _, feed := range s.feeds {
		feeds = append(feeds, feed)
	}

	sort.Slice(feeds, func(i, j int) bool {
		return feeds[i].CreatedAt.After(feeds[j].CreatedAt)
	})

	return feeds, nil
}

func (s *MemoryStore) UpsertItems(feedID string, items []model.FeedItem) (int, error) {
	if feedID == "" {
		return 0, ErrInvalidID
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.feeds[feedID]; !exists {
		return 0, ErrNotFound
	}

	bucket, ok := s.items[feedID]
	if !ok {
		bucket = make(map[string]model.FeedItem)
		s.items[feedID] = bucket
	}

	added := 0
	for _, item := range items {
		if item.ID == "" {
			continue
		}
		if _, exists := bucket[item.ID]; exists {
			continue
		}
		bucket[item.ID] = item
		added++
	}

	return added, nil
}

func (s *MemoryStore) ListItems(feedID string) ([]model.FeedItem, error) {
	if feedID == "" {
		return nil, ErrInvalidID
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, exists := s.feeds[feedID]; !exists {
		return nil, ErrNotFound
	}

	bucket, ok := s.items[feedID]
	if !ok {
		return []model.FeedItem{}, nil
	}

	items := make([]model.FeedItem, 0, len(bucket))
	for _, item := range bucket {
		items = append(items, item)
	}

	return items, nil
}
