package feed

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	mrand "math/rand"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/mmcdole/gofeed"
	"github.com/shaloong/feed-hub-mcp/internal/model"
	"github.com/shaloong/feed-hub-mcp/internal/pagination"
	"github.com/shaloong/feed-hub-mcp/internal/store"
	"go.uber.org/zap"
	"golang.org/x/time/rate"
)

var ErrFeedDisabled = errors.New("feed disabled")

// Config controls fetch behavior, retries, and rate limits.
type Config struct {
	HTTPTimeout      time.Duration
	UserAgent        string
	MaxResponseBytes int64
	RetryMax         int
	RetryBaseDelay   time.Duration
	RetryMaxDelay    time.Duration
	GlobalRPS        float64
	GlobalBurst      int
	HostRPS          float64
	HostBurst        int
	HostLimiterTTL   time.Duration
	MaxHostLimiters  int
}

// DefaultConfig returns safe defaults for feed fetching.
func DefaultConfig() Config {
	return Config{
		HTTPTimeout:      15 * time.Second,
		UserAgent:        "FeedHub/0.1",
		MaxResponseBytes: 10 << 20,
		RetryMax:         3,
		RetryBaseDelay:   500 * time.Millisecond,
		RetryMaxDelay:    5 * time.Second,
		GlobalRPS:        5,
		GlobalBurst:      5,
		HostRPS:          2,
		HostBurst:        2,
		HostLimiterTTL:   30 * time.Minute,
		MaxHostLimiters:  1024,
	}
}

// Service handles feed CRUD and fetch operations.
type Service struct {
	store         store.FeedStore
	parser        *gofeed.Parser
	client        *http.Client
	log           *zap.Logger
	cfg           Config
	globalLimiter *rate.Limiter
	hostLimiters  map[string]hostLimiterEntry
	hostMu        sync.Mutex
	lastSweep     time.Time
}

type hostLimiterEntry struct {
	limiter  *rate.Limiter
	lastSeen time.Time
}

// NewService creates a feed service with default HTTP timeouts.
func NewService(store store.FeedStore, log *zap.Logger) *Service {
	return NewServiceWithConfig(store, log, DefaultConfig())
}

// NewServiceWithConfig creates a feed service with custom configuration.
func NewServiceWithConfig(store store.FeedStore, log *zap.Logger, cfg Config) *Service {
	cfg = cfg.withDefaults()
	if log == nil {
		log = zap.NewNop()
	}

	transport := &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: 5 * time.Second, KeepAlive: 30 * time.Second}).DialContext,
		TLSHandshakeTimeout:   5 * time.Second,
		ResponseHeaderTimeout: 10 * time.Second,
		IdleConnTimeout:       90 * time.Second,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   10,
	}

	client := &http.Client{
		Timeout:   cfg.HTTPTimeout,
		Transport: transport,
	}

	parser := gofeed.NewParser()
	parser.Client = client

	service := &Service{
		store:        store,
		parser:       parser,
		client:       client,
		log:          log,
		cfg:          cfg,
		hostLimiters: make(map[string]hostLimiterEntry),
	}

	if cfg.GlobalRPS > 0 {
		service.globalLimiter = rate.NewLimiter(rate.Limit(cfg.GlobalRPS), cfg.GlobalBurst)
	}

	return service
}

func (cfg Config) withDefaults() Config {
	def := DefaultConfig()
	if cfg.HTTPTimeout == 0 {
		cfg.HTTPTimeout = def.HTTPTimeout
	}
	if cfg.UserAgent == "" {
		cfg.UserAgent = def.UserAgent
	}
	if cfg.MaxResponseBytes == 0 {
		cfg.MaxResponseBytes = def.MaxResponseBytes
	}
	if cfg.RetryMax == 0 {
		cfg.RetryMax = def.RetryMax
	}
	if cfg.RetryBaseDelay == 0 {
		cfg.RetryBaseDelay = def.RetryBaseDelay
	}
	if cfg.RetryMaxDelay == 0 {
		cfg.RetryMaxDelay = def.RetryMaxDelay
	}
	if cfg.GlobalRPS == 0 {
		cfg.GlobalRPS = def.GlobalRPS
	}
	if cfg.GlobalBurst == 0 {
		cfg.GlobalBurst = def.GlobalBurst
	}
	if cfg.HostRPS == 0 {
		cfg.HostRPS = def.HostRPS
	}
	if cfg.HostBurst == 0 {
		cfg.HostBurst = def.HostBurst
	}
	if cfg.HostLimiterTTL == 0 {
		cfg.HostLimiterTTL = def.HostLimiterTTL
	}
	if cfg.MaxHostLimiters == 0 {
		cfg.MaxHostLimiters = def.MaxHostLimiters
	}
	return cfg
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

// ListFeeds returns paginated feeds by delegating to the store implementation.
// This now relies on the store providing DB-side pagination.
func (s *Service) ListFeeds(ctx context.Context, page, pageSize int) ([]model.Feed, model.Pagination, error) {
	return s.store.ListFeeds(page, pageSize)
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

	if canUseStoreQuery(opts) {
		paged, meta, err := s.store.QueryItems(feed.ID, opts.Page, opts.PageSize, opts.Filter)
		if err != nil {
			return model.FeedFetchResult{}, err
		}
		stats.Total = meta.Total
		stats.Returned = len(paged)

		return model.FeedFetchResult{
			Feed:       feed,
			Items:      paged,
			Pagination: meta,
			Stats:      stats,
		}, nil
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
	parsed, meta, notModified, err := s.fetchURL(ctx, feed)
	if err != nil {
		return 0, 0, err
	}

	if meta.ETag != "" || meta.LastModified != "" {
		if _, err := s.store.UpdateFeedMeta(feed.ID, meta); err != nil {
			return 0, 0, err
		}
	}

	if notModified {
		s.log.Info("feed not modified", zap.String("id", feed.ID))
		return 0, 0, nil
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

func (s *Service) fetchURL(ctx context.Context, feed model.Feed) (*gofeed.Feed, model.FeedMeta, bool, error) {
	response, err := s.doRequestWithRetry(ctx, feed.URL, feed.ETag, feed.LastModified)
	if err != nil {
		return nil, model.FeedMeta{}, false, err
	}
	defer response.Body.Close()

	meta := model.FeedMeta{
		ETag:         strings.TrimSpace(response.Header.Get("ETag")),
		LastModified: strings.TrimSpace(response.Header.Get("Last-Modified")),
	}

	if response.StatusCode == http.StatusNotModified {
		return nil, meta, true, nil
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return nil, meta, false, fmt.Errorf("feed responded with status %d", response.StatusCode)
	}

	payload, err := readWithLimit(response.Body, s.cfg.MaxResponseBytes)
	if err != nil {
		return nil, meta, false, err
	}

	parsed, err := s.parser.Parse(bytes.NewReader(payload))
	if err != nil {
		return nil, meta, false, fmt.Errorf("parse feed: %w", err)
	}

	return parsed, meta, false, nil
}

func (s *Service) doRequestWithRetry(ctx context.Context, feedURL, etag, lastModified string) (*http.Response, error) {
	attempts := s.cfg.RetryMax
	if attempts < 1 {
		attempts = 1
	}

	for attempt := 1; attempt <= attempts; attempt++ {
		if err := s.waitLimiters(ctx, feedURL); err != nil {
			return nil, err
		}

		request, err := http.NewRequestWithContext(ctx, http.MethodGet, feedURL, nil)
		if err != nil {
			return nil, fmt.Errorf("build request: %w", err)
		}
		if s.cfg.UserAgent != "" {
			request.Header.Set("User-Agent", s.cfg.UserAgent)
		}
		if etag != "" {
			request.Header.Set("If-None-Match", etag)
		}
		if lastModified != "" {
			request.Header.Set("If-Modified-Since", lastModified)
		}

		response, err := s.client.Do(request)
		if !shouldRetry(err, response) || attempt == attempts {
			if err != nil {
				return nil, fmt.Errorf("fetch feed: %w", err)
			}
			return response, nil
		}

		if response != nil && response.Body != nil {
			_ = response.Body.Close()
		}

		delay := s.retryDelay(response, attempt)
		if err := sleepWithContext(ctx, delay); err != nil {
			return nil, err
		}
	}

	return nil, errors.New("exhausted retries")
}

func (s *Service) waitLimiters(ctx context.Context, feedURL string) error {
	if s.globalLimiter != nil {
		if err := s.globalLimiter.Wait(ctx); err != nil {
			return err
		}
	}

	parsed, err := url.Parse(feedURL)
	if err != nil {
		return fmt.Errorf("parse feed url %q: %w", feedURL, err)
	}
	host := parsed.Hostname()
	if host == "" {
		return nil
	}

	limiter := s.hostLimiter(host)
	if limiter == nil {
		return nil
	}

	return limiter.Wait(ctx)
}

func (s *Service) hostLimiter(host string) *rate.Limiter {
	if s.cfg.HostRPS <= 0 {
		return nil
	}

	now := time.Now()
	s.hostMu.Lock()
	defer s.hostMu.Unlock()
	s.sweepHostLimiters(now)

	entry, ok := s.hostLimiters[host]
	if !ok {
		if s.cfg.MaxHostLimiters > 0 && len(s.hostLimiters) >= s.cfg.MaxHostLimiters {
			s.evictOldestHostLimiter()
		}
		entry = hostLimiterEntry{
			limiter:  rate.NewLimiter(rate.Limit(s.cfg.HostRPS), s.cfg.HostBurst),
			lastSeen: now,
		}
		s.hostLimiters[host] = entry
		return entry.limiter
	}

	entry.lastSeen = now
	s.hostLimiters[host] = entry
	return entry.limiter
}

func (s *Service) sweepHostLimiters(now time.Time) {
	if s.cfg.HostLimiterTTL <= 0 {
		return
	}
	if !s.lastSweep.IsZero() && now.Sub(s.lastSweep) < s.cfg.HostLimiterTTL/2 {
		return
	}
	cutoff := now.Add(-s.cfg.HostLimiterTTL)
	for host, entry := range s.hostLimiters {
		if entry.lastSeen.Before(cutoff) {
			delete(s.hostLimiters, host)
		}
	}
	s.lastSweep = now
}

func (s *Service) evictOldestHostLimiter() {
	var (
		oldestHost string
		oldest     time.Time
	)

	for host, entry := range s.hostLimiters {
		if oldestHost == "" || entry.lastSeen.Before(oldest) {
			oldestHost = host
			oldest = entry.lastSeen
		}
	}

	if oldestHost != "" {
		delete(s.hostLimiters, oldestHost)
	}
}

func canUseStoreQuery(opts FetchOptions) bool {
	return !opts.Dedup && strings.TrimSpace(opts.Filter.Regex) == ""
}

func (s *Service) retryDelay(response *http.Response, attempt int) time.Duration {
	if response != nil {
		if retryAfter := parseRetryAfter(response.Header.Get("Retry-After")); retryAfter > 0 {
			if s.cfg.RetryMaxDelay > 0 && retryAfter > s.cfg.RetryMaxDelay {
				return s.cfg.RetryMaxDelay
			}
			return retryAfter
		}
	}

	base := s.cfg.RetryBaseDelay
	if base <= 0 {
		base = 500 * time.Millisecond
	}
	maxDelay := s.cfg.RetryMaxDelay
	if maxDelay <= 0 {
		maxDelay = 5 * time.Second
	}

	delay := base * time.Duration(1<<uint(attempt-1))
	if delay > maxDelay {
		delay = maxDelay
	}

	jitter := time.Duration(mrand.Int63n(int64(delay/2 + 1)))
	return delay/2 + jitter
}

func parseRetryAfter(value string) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}

	if seconds, err := strconv.Atoi(value); err == nil {
		if seconds <= 0 {
			return 0
		}
		return time.Duration(seconds) * time.Second
	}

	if parsed, err := http.ParseTime(value); err == nil {
		delay := time.Until(parsed)
		if delay < 0 {
			return 0
		}
		return delay
	}

	return 0
}

func shouldRetry(err error, response *http.Response) bool {
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return false
		}
		var netErr net.Error
		if errors.As(err, &netErr) {
			return netErr.Timeout() || netErr.Temporary()
		}
		return true
	}
	if response == nil {
		return true
	}
	status := response.StatusCode
	if status == http.StatusTooManyRequests || status == http.StatusRequestTimeout {
		return true
	}
	if status >= http.StatusInternalServerError && status <= http.StatusGatewayTimeout {
		return true
	}
	return false
}

func sleepWithContext(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func readWithLimit(reader io.Reader, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return io.ReadAll(reader)
	}

	limited := io.LimitReader(reader, maxBytes+1)
	payload, err := io.ReadAll(limited)
	if err != nil {
		return nil, err
	}
	if int64(len(payload)) > maxBytes {
		return nil, fmt.Errorf("response exceeds max size of %d bytes", maxBytes)
	}

	return payload, nil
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
