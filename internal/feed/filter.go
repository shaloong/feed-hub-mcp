package feed

import (
	"regexp"
	"strings"

	"github.com/shaloong/feed-hub-mcp/internal/model"
)

// FilterItems filters items based on keywords and regex.
func FilterItems(items []model.FeedItem, params model.FilterParams) ([]model.FeedItem, error) {
	hasKeywords := len(params.Keywords) > 0
	hasRegex := strings.TrimSpace(params.Regex) != ""

	if !hasKeywords && !hasRegex {
		return items, nil
	}

	keywords := make([]string, 0, len(params.Keywords))
	for _, kw := range params.Keywords {
		kw = strings.ToLower(strings.TrimSpace(kw))
		if kw != "" {
			keywords = append(keywords, kw)
		}
	}

	var matcher *regexp.Regexp
	if hasRegex {
		compiled, err := regexp.Compile(params.Regex)
		if err != nil {
			return nil, err
		}
		matcher = compiled
	}

	filtered := make([]model.FeedItem, 0, len(items))
	for _, item := range items {
		text := strings.ToLower(strings.TrimSpace(item.Title + " " + item.Summary + " " + item.Content + " " + item.Link))

		keywordMatch := false
		if len(keywords) > 0 {
			if params.MatchAll {
				keywordMatch = true
				for _, kw := range keywords {
					if !strings.Contains(text, kw) {
						keywordMatch = false
						break
					}
				}
			} else {
				for _, kw := range keywords {
					if strings.Contains(text, kw) {
						keywordMatch = true
						break
					}
				}
			}
		}

		regexMatch := false
		if matcher != nil {
			regexMatch = matcher.MatchString(text)
		}

		if params.MatchAll {
			if len(keywords) > 0 && !keywordMatch {
				continue
			}
			if matcher != nil && !regexMatch {
				continue
			}
			filtered = append(filtered, item)
			continue
		}

		if (len(keywords) > 0 && keywordMatch) || (matcher != nil && regexMatch) {
			filtered = append(filtered, item)
		}
	}

	return filtered, nil
}
