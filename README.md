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
