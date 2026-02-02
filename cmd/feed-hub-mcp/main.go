package main

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shaloong/feed-hub-mcp/internal/feed"
	"github.com/shaloong/feed-hub-mcp/internal/logging"
	"github.com/shaloong/feed-hub-mcp/internal/mcp"
	"github.com/shaloong/feed-hub-mcp/internal/store"
	"go.uber.org/zap"
)

func main() {
	logger, err := logging.NewLogger()
	if err != nil {
		zap.NewExample().Fatal("failed to init logger", zap.Error(err))
	}
	defer func() {
		_ = logger.Sync()
	}()

	service := feed.NewService(store.NewMemoryStore(), logger)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "feed-hub-mcp",
		Version: "0.1.0",
	}, nil)

	mcpserver.RegisterTools(server, service, logger)

	ctx := context.Background()
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		logger.Fatal("server stopped", zap.Error(err))
	}

}
