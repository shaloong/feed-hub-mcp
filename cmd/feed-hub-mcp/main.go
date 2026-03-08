package main

import (
	"context"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/shaloong/feed-hub-mcp/internal/feed"
	"github.com/shaloong/feed-hub-mcp/internal/logging"
	mcpserver "github.com/shaloong/feed-hub-mcp/internal/mcp"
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

	dbPath := os.Getenv("FEED_HUB_DB")
	if dbPath == "" {
		dbPath = "feed-hub.db"
	}

	storeBackend, err := store.NewSQLiteStore(dbPath, logger)
	if err != nil {
		logger.Fatal("failed to init sqlite store", zap.Error(err))
	}
	defer func() {
		_ = storeBackend.Close()
	}()

	feedCfg := loadFeedConfig()
	logger.Info("feed fetch config",
		zap.Duration("http_timeout", feedCfg.HTTPTimeout),
		zap.String("user_agent", feedCfg.UserAgent),
		zap.Int64("max_response_bytes", feedCfg.MaxResponseBytes),
		zap.Int("retry_max", feedCfg.RetryMax),
		zap.Duration("retry_base_delay", feedCfg.RetryBaseDelay),
		zap.Duration("retry_max_delay", feedCfg.RetryMaxDelay),
		zap.Float64("global_rps", feedCfg.GlobalRPS),
		zap.Int("global_burst", feedCfg.GlobalBurst),
		zap.Float64("host_rps", feedCfg.HostRPS),
		zap.Int("host_burst", feedCfg.HostBurst),
		zap.Duration("host_limiter_ttl", feedCfg.HostLimiterTTL),
		zap.Int("max_host_limiters", feedCfg.MaxHostLimiters),
	)

	service := feed.NewServiceWithConfig(storeBackend, logger, feedCfg)

	server := mcp.NewServer(&mcp.Implementation{
		Name:    "feed-hub-mcp",
		Version: "0.1.0",
	}, nil)

	mcpserver.RegisterTools(server, service, logger)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		logger.Fatal("server stopped", zap.Error(err))
	}

}

func loadFeedConfig() feed.Config {
	cfg := feed.DefaultConfig()

	if v, ok := getenvDuration("FEED_HUB_HTTP_TIMEOUT"); ok {
		cfg.HTTPTimeout = v
	}
	if v := os.Getenv("FEED_HUB_USER_AGENT"); v != "" {
		cfg.UserAgent = v
	}
	if v, ok := getenvInt64("FEED_HUB_MAX_RESPONSE_BYTES"); ok {
		cfg.MaxResponseBytes = v
	}
	if v, ok := getenvInt("FEED_HUB_RETRY_MAX"); ok {
		cfg.RetryMax = v
	}
	if v, ok := getenvDuration("FEED_HUB_RETRY_BASE_DELAY"); ok {
		cfg.RetryBaseDelay = v
	}
	if v, ok := getenvDuration("FEED_HUB_RETRY_MAX_DELAY"); ok {
		cfg.RetryMaxDelay = v
	}
	if v, ok := getenvFloat64("FEED_HUB_GLOBAL_RPS"); ok {
		cfg.GlobalRPS = v
	}
	if v, ok := getenvInt("FEED_HUB_GLOBAL_BURST"); ok {
		cfg.GlobalBurst = v
	}
	if v, ok := getenvFloat64("FEED_HUB_HOST_RPS"); ok {
		cfg.HostRPS = v
	}
	if v, ok := getenvInt("FEED_HUB_HOST_BURST"); ok {
		cfg.HostBurst = v
	}
	if v, ok := getenvDuration("FEED_HUB_HOST_LIMITER_TTL"); ok {
		cfg.HostLimiterTTL = v
	}
	if v, ok := getenvInt("FEED_HUB_MAX_HOST_LIMITERS"); ok {
		cfg.MaxHostLimiters = v
	}

	return cfg
}

func getenvInt(name string) (int, bool) {
	v := os.Getenv(name)
	if v == "" {
		return 0, false
	}
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func getenvInt64(name string) (int64, bool) {
	v := os.Getenv(name)
	if v == "" {
		return 0, false
	}
	parsed, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func getenvFloat64(name string) (float64, bool) {
	v := os.Getenv(name)
	if v == "" {
		return 0, false
	}
	parsed, err := strconv.ParseFloat(v, 64)
	if err != nil {
		return 0, false
	}
	return parsed, true
}

func getenvDuration(name string) (time.Duration, bool) {
	v := os.Getenv(name)
	if v == "" {
		return 0, false
	}
	parsed, err := time.ParseDuration(v)
	if err != nil {
		return 0, false
	}
	return parsed, true
}
