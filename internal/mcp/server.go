package mcpserver

import (
	"context"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shaloong/feed-hub-mcp/internal/feed"
	"github.com/shaloong/feed-hub-mcp/internal/model"
	"go.uber.org/zap"
)

// RegisterTools registers Feed Hub tools on the MCP server.
func RegisterTools(server *mcp.Server, svc *feed.Service, log *zap.Logger) {
	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_add",
		Description: "Add a new RSS/Atom/JSON feed subscription",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedAddInput) (*mcp.CallToolResult, FeedAddOutput, error) {
		created, err := svc.AddFeed(ctx, buildAddFeed(input))
		if err != nil {
			return nil, FeedAddOutput{}, err
		}

		return nil, FeedAddOutput{Feed: created}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_update",
		Description: "Update an existing feed subscription",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedUpdateInput) (*mcp.CallToolResult, FeedUpdateOutput, error) {
		id, update := buildFeedUpdate(input)
		updated, err := svc.UpdateFeed(ctx, id, update)
		if err != nil {
			return nil, FeedUpdateOutput{}, err
		}

		return nil, FeedUpdateOutput{Feed: updated}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_delete",
		Description: "Delete a feed subscription",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedDeleteInput) (*mcp.CallToolResult, FeedDeleteOutput, error) {
		if err := svc.DeleteFeed(ctx, strings.TrimSpace(input.ID)); err != nil {
			return nil, FeedDeleteOutput{}, err
		}
		return nil, FeedDeleteOutput{Deleted: true}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_get",
		Description: "Get a feed subscription by id",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedGetInput) (*mcp.CallToolResult, FeedGetOutput, error) {
		feedItem, err := svc.GetFeed(ctx, strings.TrimSpace(input.ID))
		if err != nil {
			return nil, FeedGetOutput{}, err
		}
		return nil, FeedGetOutput{Feed: feedItem}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_list",
		Description: "List feed subscriptions with pagination",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedListInput) (*mcp.CallToolResult, FeedListOutput, error) {
		feeds, meta, err := svc.ListFeeds(ctx, input.Page, input.PageSize)
		if err != nil {
			return nil, FeedListOutput{}, err
		}
		return nil, FeedListOutput{Feeds: feeds, Pagination: meta}, nil
	})

	mcp.AddTool(server, &mcp.Tool{
		Name:        "feed_fetch",
		Description: "Fetch feed items, optionally refresh, then filter/deduplicate/paginate",
	}, func(ctx context.Context, _ *mcp.CallToolRequest, input FeedFetchInput) (*mcp.CallToolResult, model.FeedFetchResult, error) {
		id, opts := buildFetchOptions(input)
		result, err := svc.FetchFeed(ctx, id, opts)
		if err != nil {
			return nil, model.FeedFetchResult{}, err
		}

		return nil, result, nil
	})

	log.Info("tools registered")
}

func deref(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func buildAddFeed(input FeedAddInput) model.Feed {
	return model.Feed{
		URL:     strings.TrimSpace(input.URL),
		Title:   strings.TrimSpace(deref(input.Title)),
		Tags:    input.Tags,
		Enabled: defaultTrue(input.Enabled),
	}
}

func buildFeedUpdate(input FeedUpdateInput) (string, feed.FeedUpdate) {
	update := feed.FeedUpdate{}
	if input.URL != nil {
		url := strings.TrimSpace(*input.URL)
		update.URL = &url
	}
	if input.Title != nil {
		title := strings.TrimSpace(*input.Title)
		update.Title = &title
	}
	if input.Tags != nil {
		update.Tags = input.Tags
	}
	if input.Enabled != nil {
		update.Enabled = input.Enabled
	}

	return strings.TrimSpace(input.ID), update
}

func buildFetchOptions(input FeedFetchInput) (string, feed.FetchOptions) {
	return strings.TrimSpace(input.ID), feed.FetchOptions{
		Refresh:  defaultTrue(input.Refresh),
		Dedup:    defaultTrue(input.Dedup),
		Filter:   input.Filter,
		Page:     input.Page,
		PageSize: input.PageSize,
	}
}

func defaultTrue(value *bool) bool {
	if value == nil {
		return true
	}
	return *value
}

// Tool inputs/outputs.

type FeedAddInput struct {
	URL     string   `json:"url" jsonschema:"Feed URL (RSS/Atom/JSON)"`
	Title   *string  `json:"title,omitempty" jsonschema:"Optional feed title"`
	Tags    []string `json:"tags,omitempty" jsonschema:"Optional tags"`
	Enabled *bool    `json:"enabled,omitempty" jsonschema:"Whether the feed is enabled"`
}

type FeedAddOutput struct {
	Feed model.Feed `json:"feed"`
}

type FeedUpdateInput struct {
	ID      string   `json:"id" jsonschema:"Feed id"`
	URL     *string  `json:"url,omitempty" jsonschema:"Feed URL"`
	Title   *string  `json:"title,omitempty" jsonschema:"Feed title"`
	Tags    []string `json:"tags,omitempty" jsonschema:"Tags"`
	Enabled *bool    `json:"enabled,omitempty" jsonschema:"Whether the feed is enabled"`
}

type FeedUpdateOutput struct {
	Feed model.Feed `json:"feed"`
}

type FeedDeleteInput struct {
	ID string `json:"id" jsonschema:"Feed id"`
}

type FeedDeleteOutput struct {
	Deleted bool `json:"deleted"`
}

type FeedGetInput struct {
	ID string `json:"id" jsonschema:"Feed id"`
}

type FeedGetOutput struct {
	Feed model.Feed `json:"feed"`
}

type FeedListInput struct {
	Page     int `json:"page,omitempty" jsonschema:"Page number"`
	PageSize int `json:"page_size,omitempty" jsonschema:"Page size"`
}

type FeedListOutput struct {
	Feeds      []model.Feed     `json:"feeds"`
	Pagination model.Pagination `json:"pagination"`
}

type FeedFetchInput struct {
	ID       string             `json:"id" jsonschema:"Feed id"`
	Refresh  *bool              `json:"refresh,omitempty" jsonschema:"Refresh from remote before listing"`
	Dedup    *bool              `json:"dedup,omitempty" jsonschema:"Whether to deduplicate items"`
	Filter   model.FilterParams `json:"filter,omitempty" jsonschema:"Filter parameters"`
	Page     int                `json:"page,omitempty" jsonschema:"Page number"`
	PageSize int                `json:"page_size,omitempty" jsonschema:"Page size"`
}
