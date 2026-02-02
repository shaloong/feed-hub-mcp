package feed

import "github.com/shaloong/feed-hub-mcp/internal/model"

// DedupeItems removes duplicate items by ID while preserving order.
func DedupeItems(items []model.FeedItem) []model.FeedItem {
	seen := make(map[string]struct{}, len(items))
	result := make([]model.FeedItem, 0, len(items))
	for _, item := range items {
		if item.ID == "" {
			result = append(result, item)
			continue
		}
		if _, ok := seen[item.ID]; ok {
			continue
		}
		seen[item.ID] = struct{}{}
		result = append(result, item)
	}

	return result
}
