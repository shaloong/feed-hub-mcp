# Feed Hub MCP

An MCP server for aggregating RSS/Atom/JSON feeds. Provides tools to manage feed subscriptions and fetch items with filtering, deduplication, and pagination.

## Features

- **Feed Management** — Add, update, delete, list, and fetch feeds
- **Multi-format Parsing** — RSS, Atom, and JSON feeds via `gofeed`
- **Filtering & Deduplication** — Keyword/regex filtering, automatic deduplication
- **Pagination** — Cursor-based pagination for large result sets
- **Rate Limiting** — Global and per-host request throttling
- **Retry Logic** — Configurable retry with exponential backoff
- **Clean Shutdown** — Signal-aware (`SIGINT`/`SIGTERM`) termination

## Requirements

- Go 1.24+

## Quick Start

```powershell
# Run the MCP server (stdio transport)
go run ./cmd/feed-hub-mcp

# With custom DB and debug logging
$env:FEED_HUB_DB = 'feed-hub.db'
$env:LOG_LEVEL = 'debug'
go run ./cmd/feed-hub-mcp
```

The server communicates over stdio. Connect via any MCP client.

## Configuration

| Variable | Default | Description |
| -------- | ------- | ----------- |
| `FEED_HUB_DB` | `feed-hub.db` | SQLite database path |
| `LOG_LEVEL` | `info` | Log level: `debug`, `info`, `warn`, `error` |
| `FEED_HUB_HTTP_TIMEOUT` | `15s` | HTTP timeout for remote feed requests |
| `FEED_HUB_USER_AGENT` | `FeedHub/0.1` | User-Agent header for feed requests |
| `FEED_HUB_MAX_RESPONSE_BYTES` | `10485760` | Max response size (bytes) |
| `FEED_HUB_RETRY_MAX` | `3` | Max retry attempts |
| `FEED_HUB_RETRY_BASE_DELAY` | `500ms` | Base backoff delay |
| `FEED_HUB_RETRY_MAX_DELAY` | `5s` | Max backoff delay |
| `FEED_HUB_GLOBAL_RPS` | `5` | Global requests per second |
| `FEED_HUB_GLOBAL_BURST` | `5` | Global rate limiter burst |
| `FEED_HUB_HOST_RPS` | `2` | Per-host requests per second |
| `FEED_HUB_HOST_BURST` | `2` | Per-host burst |
| `FEED_HUB_HOST_LIMITER_TTL` | `30m` | Per-host limiter cache TTL |
| `FEED_HUB_MAX_HOST_LIMITERS` | `1024` | Host limiter cache size cap |

## MCP Tools

| Tool | Description |
| ---- | ----------- |
| `feed_add` | Add a new feed subscription |
| `feed_update` | Update an existing feed |
| `feed_delete` | Delete a feed |
| `feed_get` | Get a feed by ID |
| `feed_list` | List feeds with pagination |
| `feed_fetch` | Fetch items with optional refresh, filter, dedup, pagination |

### feed_add

Add a new feed source by URL.

```json
{"tool": "feed_add", "input": {"url": "https://example.com/rss"}}
```

Response:

```json
{
  "id": "abc123",
  "title": "Example Blog",
  "url": "https://example.com/rss",
  "type": "rss",
  "created_at": "2026-04-05T00:00:00Z"
}
```

### feed_list

List all feeds with pagination.

```json
{"tool": "feed_list", "input": {"page": 1, "page_size": 20}}
```

### feed_fetch

Fetch items from a feed with optional filtering and deduplication.

```json
{
  "tool": "feed_fetch",
  "input": {
    "id": "<feed-id>",
    "refresh": true,
    "keyword": "golang",
    "regex": "^Go\\s",
    "dedup": true,
    "page": 1,
    "page_size": 20
  }
}
```

Parameters:

- `refresh` — Re-fetch from source (default: `false`)
- `keyword` — Filter items containing this keyword
- `regex` — Filter items matching this regex pattern
- `dedup` — Enable deduplication (default: `false`)
- `page` / `page_size` — Pagination controls

## Supported Feed Formats

- RSS 2.0
- Atom 1.0
- JSON Feed 1.1

## Architecture Notes

- **Fetching is manual** — No built-in scheduler; call `feed_fetch` to update
- **Store-side optimization** — When `dedup` and `regex` are not requested, filtering and pagination run at the SQLite level for performance
- **Deduplication & regex** — Processed at the service layer, may require full in-memory scan

## Project Structure

```
cmd/feed-hub-mcp/    Entry point
internal/
  feed/              Feed models and metadata
  store/             SQLite storage and queries
  fetch/             HTTP fetching with retry/rate-limit
  parse/             Feed parsing (gofeed)
  mcp/               MCP tool handlers
```
