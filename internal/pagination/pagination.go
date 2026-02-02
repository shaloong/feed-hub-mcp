package pagination

import "github.com/shaloong/feed-hub-mcp/internal/model"

const (
	defaultPage     = 1
	defaultPageSize = 20
	maxPageSize     = 100
)

// Normalize ensures sane pagination values.
func Normalize(page, pageSize int) (int, int) {
	if page <= 0 {
		page = defaultPage
	}
	if pageSize <= 0 {
		pageSize = defaultPageSize
	}
	if pageSize > maxPageSize {
		pageSize = maxPageSize
	}
	return page, pageSize
}

// Apply paginates a slice and returns the page plus pagination metadata.
func Apply[T any](items []T, page, pageSize int) ([]T, model.Pagination) {
	page, pageSize = Normalize(page, pageSize)

	total := len(items)
	start := (page - 1) * pageSize
	if start > total {
		start = total
	}
	end := start + pageSize
	if end > total {
		end = total
	}

	paged := items[start:end]
	totalPages := total / pageSize
	if total%pageSize != 0 {
		totalPages++
	}

	return paged, model.Pagination{
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
	}
}
