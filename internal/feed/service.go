package feed

import (
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/shaloong/feed-hub-mcp/internal/model"
	"github.com/shaloong/feed-hub-mcp/internal/pagination"
	"github.com/shaloong/feed-hub-mcp/internal/store"
	"go.uber.org/zap"
)

var ErrFeedDisabled = errors.New("feed disabled")

// Service handles feed CRUD and fetch operations.
type Service struct {
	store  store.FeedStore
	parser *gofeed.Parser
	client *http.Client
	log    *zap.Logger
}

// NewService creates a feed service with default HTTP timeouts.
func NewService(store store.FeedStore, log *zap.Logger) *Service {
	client := &http.Client{Timeout: 15 * time.Second}
	parser := gofeed.NewParser()
	parser.Client = client

	return &Service{
		store:  store,
		parser: parser,
		client: client,
		log:    log,
	}
}

// AddFeed registers a new feed.
func (s *Service) AddFeed(ctx context.Context, feed model.Feed) (model.Feed, error) {
	if strings.TrimSpace(feed.URL) == "" {
		return model.Feed{}, store.ErrInvalidURL
	}
	if _, err := url.ParseRequestURI(feed.URL); err != nil {
		return model.Feed{}, store.ErrInvalidURL
	}

	id, err := newID()
	if err != nil {
		return model.Feed{}, fmt.Errorf("generate id: %w", err)
	}

	now := time.Now().UTC()
	feed.ID = id
	feed.CreatedAt = now
	feed.UpdatedAt = now
	if feed.Tags == nil {
		feed.Tags = []string{}
	}

	created, err := s.store.AddFeed(feed)
	if err != nil {
		return model.Feed{}, err
	}

	s.log.Info("feed added", zap.String("id", created.ID), zap.String("url", created.URL))
	return created, nil
}

// UpdateFeed modifies an existing feed.
func (s *Service) UpdateFeed(ctx context.Context, id string, update FeedUpdate) (model.Feed, error) {
	feed, err := s.store.GetFeed(id)
	if err != nil {
		return model.Feed{}, err
	}

	if update.URL != nil {
		if strings.TrimSpace(*update.URL) == "" {
			return model.Feed{}, store.ErrInvalidURL
		}
		if _, err := url.ParseRequestURI(*update.URL); err != nil {
			return model.Feed{}, store.ErrInvalidURL
		}
		feed.URL = *update.URL
	}
	if update.Title != nil {
		feed.Title = *update.Title
	}
	if update.Tags != nil {
		feed.Tags = update.Tags
	}
	if update.Enabled != nil {
		feed.Enabled = *update.Enabled
	}

	feed.UpdatedAt = time.Now().UTC()
	updated, err := s.store.UpdateFeed(feed)
	if err != nil {
		return model.Feed{}, err
	}

	s.log.Info("feed updated", zap.String("id", updated.ID))
	return updated, nil
}

// DeleteFeed removes a feed.
func (s *Service) DeleteFeed(ctx context.Context, id string) error {
	if err := s.store.DeleteFeed(id); err != nil {
		return err
	}

	s.log.Info("feed deleted", zap.String("id", id))
	return nil
}

// GetFeed retrieves a feed by id.
func (s *Service) GetFeed(ctx context.Context, id string) (model.Feed, error) {
	return s.store.GetFeed(id)
}

// ListFeeds returns all feeds, sorted by creation time desc.
func (s *Service) ListFeeds(ctx context.Context, page, pageSize int) ([]model.Feed, model.Pagination, error) {
	feeds, err := s.store.ListFeeds()
	if err != nil {
		return nil, model.Pagination{}, err
	}

	sort.Slice(feeds, func(i, j int) bool {
		return feeds[i].CreatedAt.After(feeds[j].CreatedAt)
	})

	paged, meta := pagination.Apply(feeds, page, pageSize)
	return paged, meta, nil
}

// FetchOptions controls a fetch/list operation.
type FetchOptions struct {
	Refresh  bool
	Filter   model.FilterParams
	Dedup    bool
	Page     int
	PageSize int
}

// FeedUpdate defines fields for updating a feed.
type FeedUpdate struct {
	URL     *string
	Title   *string
	Tags    []string
	Enabled *bool
}

// FetchFeed refreshes items if requested, then filters/paginates stored items.
func (s *Service) FetchFeed(ctx context.Context, id string, opts FetchOptions) (model.FeedFetchResult, error) {
	feed, err := s.store.GetFeed(id)
	if err != nil {
		return model.FeedFetchResult{}, err
	}
	if !feed.Enabled && opts.Refresh {
		return model.FeedFetchResult{}, ErrFeedDisabled
	}

	stats := model.FetchStats{}
	if opts.Refresh {
		fetched, added, err := s.fetchAndStore(ctx, feed)
		if err != nil {
			return model.FeedFetchResult{}, err
		}
		stats.Fetched = fetched
		stats.Added = added
	}

	items, err := s.store.ListItems(feed.ID)
	if err != nil {
		return model.FeedFetchResult{}, err
	}

	items = sortItems(items)
	if opts.Dedup {
		items = DedupeItems(items)
	}

	filtered, err := FilterItems(items, opts.Filter)
	if err != nil {
		return model.FeedFetchResult{}, err
	}

	paged, meta := pagination.Apply(filtered, opts.Page, opts.PageSize)
	stats.Total = meta.Total
	stats.Returned = len(paged)

	return model.FeedFetchResult{
		Feed:       feed,
		Items:      paged,
		Pagination: meta,
		Stats:      stats,
	}, nil
}

func (s *Service) fetchAndStore(ctx context.Context, feed model.Feed) (int, int, error) {
	parsed, err := s.fetchURL(ctx, feed.URL)
	if err != nil {
		return 0, 0, err
	}

	items := make([]model.FeedItem, 0, len(parsed.Items))
	for _, item := range parsed.Items {
		items = append(items, mapItem(feed.ID, item))
	}

	added, err := s.store.UpsertItems(feed.ID, items)
	if err != nil {
		return 0, 0, err
	}

	s.log.Info("feed fetched",
		zap.String("id", feed.ID),
		zap.Int("fetched", len(items)),
		zap.Int("added", added),
	)

	return len(items), added, nil
}

func (s *Service) fetchURL(ctx context.Context, feedURL string) (*gofeed.Feed, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build request: %w", err)
	}

	response, err := s.client.Do(request)
	if err != nil {
		return nil, fmt.Errorf("fetch feed: %w", err)
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("feed responded with status %d", response.StatusCode)
	}

	parsed, err := s.parser.Parse(response.Body)
	if err != nil {
		return nil, fmt.Errorf("parse feed: %w", err)
	}

	return parsed, nil
}

func sortItems(items []model.FeedItem) []model.FeedItem {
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
	return items
}

func mapItem(feedID string, item *gofeed.Item) model.FeedItem {
	if item == nil {
		return model.FeedItem{}
	}

	key := dedupeKey(item)
	authors := make([]string, 0, len(item.Authors))
	for _, author := range item.Authors {
		if author == nil {
			continue
		}
		if author.Name != "" {
			authors = append(authors, author.Name)
		} else if author.Email != "" {
			authors = append(authors, author.Email)
		}
	}

	categories := make([]string, 0, len(item.Categories))
	for _, category := range item.Categories {
		if strings.TrimSpace(category) != "" {
			categories = append(categories, category)
		}
	}

	publishedAt := time.Time{}
	if item.PublishedParsed != nil {
		publishedAt = item.PublishedParsed.UTC()
	}
	updatedAt := time.Time{}
	if item.UpdatedParsed != nil {
		updatedAt = item.UpdatedParsed.UTC()
	}

	return model.FeedItem{
		ID:          key,
		FeedID:      feedID,
		Title:       strings.TrimSpace(item.Title),
		Link:        strings.TrimSpace(item.Link),
		Summary:     strings.TrimSpace(item.Description),
		Content:     strings.TrimSpace(item.Content),
		PublishedAt: publishedAt,
		UpdatedAt:   updatedAt,
		GUID:        strings.TrimSpace(item.GUID),
		Authors:     authors,
		Categories:  categories,
	}
}

func dedupeKey(item *gofeed.Item) string {
	if item == nil {
		return ""
	}
	if strings.TrimSpace(item.GUID) != "" {
		return strings.TrimSpace(item.GUID)
	}
	if strings.TrimSpace(item.Link) != "" {
		return strings.TrimSpace(item.Link)
	}
	if strings.TrimSpace(item.Title) != "" || strings.TrimSpace(item.Published) != "" {
		return strings.TrimSpace(item.Title) + "|" + strings.TrimSpace(item.Published)
	}

	hasher := sha1String(strings.TrimSpace(item.Description) + "|" + strings.TrimSpace(item.Content))
	return hasher
}

func sha1String(value string) string {
	sum := sha1.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

func newID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}
