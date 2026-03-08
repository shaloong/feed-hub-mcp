package store

import (
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
	"github.com/shaloong/feed-hub-mcp/internal/pagination"
)

// MemoryStore is an in-memory implementation of FeedStore.
type MemoryStore struct {
	mu    sync.RWMutex
	feeds map[string]model.Feed
	items map[string]map[string]model.FeedItem
}

var _ FeedStore = (*MemoryStore)(nil)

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

func (s *MemoryStore) ListFeeds(page, pageSize int) ([]model.Feed, model.Pagination, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	feeds := make([]model.Feed, 0, len(s.feeds))
	for _, feed := range s.feeds {
		feeds = append(feeds, feed)
	}

	sort.Slice(feeds, func(i, j int) bool {
		return feeds[i].CreatedAt.After(feeds[j].CreatedAt)
	})

	paged, meta := pagination.Apply(feeds, page, pageSize)
	return paged, meta, nil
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

	sort.Slice(items, func(i, j int) bool {
		iTime := items[i].PublishedAt
		if iTime.IsZero() {
			iTime = items[i].UpdatedAt
		}
		jTime := items[j].PublishedAt
		if jTime.IsZero() {
			jTime = items[j].UpdatedAt
		}
		if iTime.Equal(jTime) {
			return items[i].Title < items[j].Title
		}
		return iTime.After(jTime)
	})

	return items, nil
}

func (s *MemoryStore) QueryItems(feedID string, page, pageSize int, filter model.FilterParams) ([]model.FeedItem, model.Pagination, error) {
	items, err := s.ListItems(feedID)
	if err != nil {
		return nil, model.Pagination{}, err
	}

	keywords := make([]string, 0, len(filter.Keywords))
	for _, kw := range filter.Keywords {
		normalized := strings.ToLower(strings.TrimSpace(kw))
		if normalized != "" {
			keywords = append(keywords, normalized)
		}
	}

	if len(keywords) > 0 {
		filtered := make([]model.FeedItem, 0, len(items))
		for _, item := range items {
			text := strings.ToLower(item.Title + " " + item.Summary + " " + item.Content + " " + item.Link)
			if matchesKeywords(text, keywords, filter.MatchAll) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	paged, meta := pagination.Apply(items, page, pageSize)
	return paged, meta, nil
}

func matchesKeywords(text string, keywords []string, matchAll bool) bool {
	if len(keywords) == 0 {
		return true
	}

	if matchAll {
		for _, kw := range keywords {
			if !strings.Contains(text, kw) {
				return false
			}
		}
		return true
	}

	for _, kw := range keywords {
		if strings.Contains(text, kw) {
			return true
		}
	}

	return false
}
