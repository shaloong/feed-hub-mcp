package store

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/shaloong/feed-hub-mcp/internal/model"
	"go.uber.org/zap"
	_ "modernc.org/sqlite"
)

const (
	sqliteTimeLayout = time.RFC3339Nano
)

// SQLiteStore is a SQLite-backed implementation of FeedStore.
type SQLiteStore struct {
	db   *sql.DB
	log  *zap.Logger
	path string
}

func NewSQLiteStore(path string, log *zap.Logger) (*SQLiteStore, error) {
	if path == "" {
		return nil, ErrInvalidPath
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	if log == nil {
		log = zap.NewNop()
	}

	store := &SQLiteStore{db: db, log: log, path: path}
	if err := store.init(); err != nil {
		_ = db.Close()
		return nil, err
	}

	return store, nil
}

func (s *SQLiteStore) Close() error {
	return s.db.Close()
}

func (s *SQLiteStore) init() error {
	if _, err := s.db.Exec(`PRAGMA journal_mode=WAL;`); err != nil {
		return fmt.Errorf("enable WAL: %w", err)
	}
	if _, err := s.db.Exec(`PRAGMA foreign_keys=ON;`); err != nil {
		return fmt.Errorf("enable foreign_keys: %w", err)
	}
	if _, err := s.db.Exec(`PRAGMA busy_timeout=5000;`); err != nil {
		return fmt.Errorf("set busy_timeout: %w", err)
	}

	schema := []string{
		`CREATE TABLE IF NOT EXISTS feeds (
			id TEXT PRIMARY KEY,
			url TEXT NOT NULL,
			title TEXT NOT NULL,
			tags TEXT NOT NULL,
			enabled INTEGER NOT NULL,
			etag TEXT NOT NULL,
			last_modified TEXT NOT NULL,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS items (
			feed_id TEXT NOT NULL,
			item_id TEXT NOT NULL,
			title TEXT,
			link TEXT,
			summary TEXT,
			content TEXT,
			published_at TEXT,
			updated_at TEXT,
			guid TEXT,
			authors TEXT,
			categories TEXT,
			PRIMARY KEY (feed_id, item_id),
			FOREIGN KEY(feed_id) REFERENCES feeds(id) ON DELETE CASCADE
		);`,
		`CREATE INDEX IF NOT EXISTS idx_items_feed_published ON items(feed_id, published_at DESC);`,
	}

	for _, stmt := range schema {
		if _, err := s.db.Exec(stmt); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}

	s.log.Info("sqlite store initialized", zap.String("path", s.path))
	return nil
}

func (s *SQLiteStore) AddFeed(feed model.Feed) (model.Feed, error) {
	if feed.ID == "" {
		return model.Feed{}, ErrInvalidID
	}

	tags, err := marshalJSON(feed.Tags)
	if err != nil {
		return model.Feed{}, err
	}

	result, err := s.db.Exec(
		`INSERT OR IGNORE INTO feeds (id, url, title, tags, enabled, etag, last_modified, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);`,
		feed.ID,
		feed.URL,
		feed.Title,
		tags,
		boolToInt(feed.Enabled),
		feed.ETag,
		feed.LastModified,
		formatTime(feed.CreatedAt),
		formatTime(feed.UpdatedAt),
	)
	if err != nil {
		return model.Feed{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return model.Feed{}, err
	}
	if rows == 0 {
		return model.Feed{}, ErrDuplicate
	}

	return feed, nil
}

func (s *SQLiteStore) UpdateFeed(feed model.Feed) (model.Feed, error) {
	if feed.ID == "" {
		return model.Feed{}, ErrInvalidID
	}

	tags, err := marshalJSON(feed.Tags)
	if err != nil {
		return model.Feed{}, err
	}

	result, err := s.db.Exec(
		`UPDATE feeds SET url = ?, title = ?, tags = ?, enabled = ?, etag = ?, last_modified = ?, updated_at = ? WHERE id = ?;`,
		feed.URL,
		feed.Title,
		tags,
		boolToInt(feed.Enabled),
		feed.ETag,
		feed.LastModified,
		formatTime(feed.UpdatedAt),
		feed.ID,
	)
	if err != nil {
		return model.Feed{}, err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return model.Feed{}, err
	}
	if rows == 0 {
		return model.Feed{}, ErrNotFound
	}

	return feed, nil
}

func (s *SQLiteStore) UpdateFeedMeta(id string, meta model.FeedMeta) (model.Feed, error) {
	if id == "" {
		return model.Feed{}, ErrInvalidID
	}

	feed, err := s.GetFeed(id)
	if err != nil {
		return model.Feed{}, err
	}

	if meta.ETag != "" {
		feed.ETag = meta.ETag
	}
	if meta.LastModified != "" {
		feed.LastModified = meta.LastModified
	}
	feed.UpdatedAt = time.Now().UTC()

	return s.UpdateFeed(feed)
}

func (s *SQLiteStore) DeleteFeed(id string) error {
	if id == "" {
		return ErrInvalidID
	}

	result, err := s.db.Exec(`DELETE FROM feeds WHERE id = ?;`, id)
	if err != nil {
		return err
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return ErrNotFound
	}

	return nil
}

func (s *SQLiteStore) GetFeed(id string) (model.Feed, error) {
	if id == "" {
		return model.Feed{}, ErrInvalidID
	}

	row := s.db.QueryRow(`SELECT id, url, title, tags, enabled, etag, last_modified, created_at, updated_at FROM feeds WHERE id = ?;`, id)
	return scanFeed(row)
}

// ListFeeds returns a paginated list of feeds using SQL LIMIT/OFFSET and a COUNT.
func (s *SQLiteStore) ListFeeds(page, pageSize int) ([]model.Feed, model.Pagination, error) {
	// Normalize pagination similar to pagination.Normalize to keep behavior consistent.
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// Count total
	var total int
	if err := s.db.QueryRow(`SELECT COUNT(1) FROM feeds;`).Scan(&total); err != nil {
		return nil, model.Pagination{}, err
	}

	offset := (page - 1) * pageSize
	rows, err := s.db.Query(`SELECT id, url, title, tags, enabled, etag, last_modified, created_at, updated_at FROM feeds ORDER BY created_at DESC LIMIT ? OFFSET ?;`, pageSize, offset)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	defer rows.Close()

	feeds := []model.Feed{}
	for rows.Next() {
		feed, err := scanFeed(rows)
		if err != nil {
			return nil, model.Pagination{}, err
		}
		feeds = append(feeds, feed)
	}
	if err := rows.Err(); err != nil {
		return nil, model.Pagination{}, err
	}

	// calculate total pages
	totalPages := total / pageSize
	if total%pageSize != 0 {
		totalPages++
	}

	return feeds, model.Pagination{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}, nil
}

func (s *SQLiteStore) UpsertItems(feedID string, items []model.FeedItem) (int, error) {
	if feedID == "" {
		return 0, ErrInvalidID
	}

	if _, err := s.GetFeed(feedID); err != nil {
		return 0, err
	}

	tx, err := s.db.Begin()
	if err != nil {
		return 0, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	stmt, err := tx.Prepare(`INSERT OR IGNORE INTO items (feed_id, item_id, title, link, summary, content, published_at, updated_at, guid, authors, categories)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	added := 0
	for _, item := range items {
		if item.ID == "" {
			continue
		}
		authors, err := marshalJSON(item.Authors)
		if err != nil {
			return 0, err
		}
		categories, err := marshalJSON(item.Categories)
		if err != nil {
			return 0, err
		}

		res, execErr := stmt.Exec(
			feedID,
			item.ID,
			item.Title,
			item.Link,
			item.Summary,
			item.Content,
			formatTime(item.PublishedAt),
			formatTime(item.UpdatedAt),
			item.GUID,
			authors,
			categories,
		)
		if execErr != nil {
			return 0, execErr
		}
		rows, err := res.RowsAffected()
		if err != nil {
			return 0, err
		}
		if rows > 0 {
			added += int(rows)
		}
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return added, nil
}

func (s *SQLiteStore) ListItems(feedID string) ([]model.FeedItem, error) {
	if feedID == "" {
		return nil, ErrInvalidID
	}

	if _, err := s.GetFeed(feedID); err != nil {
		return nil, err
	}

	rows, err := s.db.Query(
		`SELECT item_id, feed_id, title, link, summary, content, published_at, updated_at, guid, authors, categories
		 FROM items WHERE feed_id = ? ORDER BY published_at DESC, updated_at DESC, title ASC;`,
		feedID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items, err := scanItemsRows(rows)
	if err != nil {
		return nil, err
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (s *SQLiteStore) QueryItems(feedID string, page, pageSize int, filter model.FilterParams) ([]model.FeedItem, model.Pagination, error) {
	if feedID == "" {
		return nil, model.Pagination{}, ErrInvalidID
	}

	if _, err := s.GetFeed(feedID); err != nil {
		return nil, model.Pagination{}, err
	}

	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	where := "feed_id = ?"
	args := []any{feedID}

	keywords := make([]string, 0, len(filter.Keywords))
	for _, kw := range filter.Keywords {
		normalized := strings.ToLower(strings.TrimSpace(kw))
		if normalized != "" {
			keywords = append(keywords, normalized)
		}
	}

	if len(keywords) > 0 {
		joiner := " OR "
		if filter.MatchAll {
			joiner = " AND "
		}

		parts := make([]string, 0, len(keywords))
		for _, kw := range keywords {
			parts = append(parts, "LOWER(COALESCE(title,'' ) || ' ' || COALESCE(summary,'' ) || ' ' || COALESCE(content,'' ) || ' ' || COALESCE(link,'' )) LIKE ?")
			args = append(args, "%"+kw+"%")
		}

		where += " AND (" + strings.Join(parts, joiner) + ")"
	}

	countQuery := "SELECT COUNT(1) FROM items WHERE " + where + ";"
	var total int
	if err := s.db.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, model.Pagination{}, err
	}

	offset := (page - 1) * pageSize
	selectQuery := "SELECT item_id, feed_id, title, link, summary, content, published_at, updated_at, guid, authors, categories FROM items WHERE " + where + " ORDER BY published_at DESC, updated_at DESC, title ASC LIMIT ? OFFSET ?;"
	selectArgs := append(append([]any{}, args...), pageSize, offset)

	rows, err := s.db.Query(selectQuery, selectArgs...)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	defer rows.Close()

	items, err := scanItemsRows(rows)
	if err != nil {
		return nil, model.Pagination{}, err
	}
	if err := rows.Err(); err != nil {
		return nil, model.Pagination{}, err
	}

	totalPages := total / pageSize
	if total%pageSize != 0 {
		totalPages++
	}

	return items, model.Pagination{Page: page, PageSize: pageSize, Total: total, TotalPages: totalPages}, nil
}

func scanItemsRows(rows *sql.Rows) ([]model.FeedItem, error) {
	items := []model.FeedItem{}
	for rows.Next() {
		var (
			item        model.FeedItem
			publishedAt string
			updatedAt   string
			authors     string
			categories  string
		)

		if err := rows.Scan(
			&item.ID,
			&item.FeedID,
			&item.Title,
			&item.Link,
			&item.Summary,
			&item.Content,
			&publishedAt,
			&updatedAt,
			&item.GUID,
			&authors,
			&categories,
		); err != nil {
			return nil, err
		}

		item.PublishedAt = parseTime(publishedAt)
		item.UpdatedAt = parseTime(updatedAt)
		item.Authors = unmarshalJSONSlice(authors)
		item.Categories = unmarshalJSONSlice(categories)

		items = append(items, item)
	}

	return items, nil
}

func scanFeed(scanner interface{ Scan(dest ...any) error }) (model.Feed, error) {
	var (
		feed      model.Feed
		tags      string
		createdAt string
		updatedAt string
		enabled   int
	)

	if err := scanner.Scan(
		&feed.ID,
		&feed.URL,
		&feed.Title,
		&tags,
		&enabled,
		&feed.ETag,
		&feed.LastModified,
		&createdAt,
		&updatedAt,
	); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.Feed{}, ErrNotFound
		}
		return model.Feed{}, err
	}

	feed.Tags = unmarshalJSONSlice(tags)
	feed.Enabled = enabled != 0
	feed.CreatedAt = parseTime(createdAt)
	feed.UpdatedAt = parseTime(updatedAt)

	return feed, nil
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(sqliteTimeLayout)
}

func parseTime(value string) time.Time {
	if value == "" {
		return time.Time{}
	}

	parsed, err := time.Parse(sqliteTimeLayout, value)
	if err != nil {
		return time.Time{}
	}
	return parsed
}

func marshalJSON(value any) (string, error) {
	if value == nil {
		return "[]", nil
	}

	payload, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return string(payload), nil
}

func unmarshalJSONSlice(value string) []string {
	if value == "" {
		return []string{}
	}

	var result []string
	if err := json.Unmarshal([]byte(value), &result); err != nil {
		return []string{}
	}
	return result
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
