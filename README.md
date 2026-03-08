# Feed Hub MCP

Feed Hub is an MCP (Model Context Protocol) server for aggregating RSS/Atom/JSON feeds. It provides MCP tools to manage feed subscriptions and fetch items with filtering, deduplication, and pagination.

## Features

- Feed CRUD: add/update/delete/list/get feed sources
- Fetch + parse RSS/Atom/JSON feeds via `gofeed`
- Keyword/regex filtering, deduplication, pagination
- Structured logging with `zap`
- SQLite storage (local file, portable)

## Requirements

- Go 1.24+

## Run

Run the MCP server (stdio transport) from the repository root:

```powershell
go run ./cmd/feed-hub-mcp
```

The server runs over stdio as an MCP server. Use your preferred MCP client or the `go-sdk` to communicate with the server tools.

## Configuration

- `FEED_HUB_DB`: path to SQLite DB file. Defaults to `feed-hub.db` in the working directory if not set.
- `LOG_LEVEL`: zap log level (e.g. `debug`, `info`, `warn`, `error`). Example: `LOG_LEVEL=debug`.
- `FEED_HUB_HTTP_TIMEOUT`: HTTP timeout duration for remote feed requests (default: `15s`).
- `FEED_HUB_USER_AGENT`: custom User-Agent for feed requests (default: `FeedHub/0.1`).
- `FEED_HUB_MAX_RESPONSE_BYTES`: max response body size in bytes before aborting parse (default: `10485760`).
- `FEED_HUB_RETRY_MAX`: max retry attempts for transient failures (default: `3`).
- `FEED_HUB_RETRY_BASE_DELAY`: base backoff delay (default: `500ms`).
- `FEED_HUB_RETRY_MAX_DELAY`: max backoff delay cap (default: `5s`).
- `FEED_HUB_GLOBAL_RPS`: global request-per-second limit across all feeds (default: `5`).
- `FEED_HUB_GLOBAL_BURST`: global rate limiter burst (default: `5`).
- `FEED_HUB_HOST_RPS`: per-host request-per-second limit (default: `2`).
- `FEED_HUB_HOST_BURST`: per-host burst (default: `2`).
- `FEED_HUB_HOST_LIMITER_TTL`: idle TTL before per-host limiter cache eviction (default: `30m`).
- `FEED_HUB_MAX_HOST_LIMITERS`: hard cap for host limiter cache size (default: `1024`).

Example using PowerShell to run with a custom DB and debug logging:

```powershell
$env:FEED_HUB_DB = 'C:\path\to\feed-hub.db'; $env:LOG_LEVEL = 'debug'; go run ./cmd/feed-hub-mcp
```

## MCP Tools

- `feed_add`: Add a new feed subscription
- `feed_update`: Update an existing feed
- `feed_delete`: Delete a feed
- `feed_get`: Get a feed by id
- `feed_list`: List feeds with pagination
- `feed_fetch`: Fetch items (optional refresh), filter, deduplicate, paginate

### Example (pseudo)

```json
{"tool":"feed_add","input":{"url":"https://example.com/rss"}}
```

```json
{"tool":"feed_fetch","input":{"id":"<feed-id>","refresh":true,"dedup":true,"page":1,"page_size":20}}
```

## Notes

- Fetching is manual via `feed_fetch` (no scheduler yet).
- Background scheduling and LLM-based summarization are not implemented yet.
- Server shutdown is signal-aware (`SIGINT` / `SIGTERM`) for clean process termination.

## Performance Notes

- `feed_fetch` now uses store-side pagination and keyword filtering when dedup and regex filters are not requested.
- Regex filtering and deduplication still run at service layer and may require full in-memory processing for correctness.
