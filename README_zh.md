# Feed Hub MCP

RSS/Atom/JSON 订阅聚合的 MCP 服务器。提供工具来管理订阅源并获取内容，支持过滤、去重和分页。

## 功能特性

- **订阅管理** — 添加、更新、删除、列出和获取订阅源
- **多格式解析** — 通过 `gofeed` 解析 RSS、Atom 和 JSON Feed
- **过滤与去重** — 关键词/正则过滤，自动去重
- **分页** — 基于游标的大结果集分页
- **速率限制** — 全局及单主机请求限流
- **重试机制** — 可配置指数退避重试
- **优雅退出** — 支持 `SIGINT`/`SIGTERM` 信号

## 环境要求

- Go 1.24+

## 快速开始

```powershell
# 运行 MCP 服务器（stdio 传输）
go run ./cmd/feed-hub-mcp

# 指定自定义数据库并开启调试日志
$env:FEED_HUB_DB = 'feed-hub.db'
$env:LOG_LEVEL = 'debug'
go run ./cmd/feed-hub-mcp
```

服务器通过 stdio 通信，连接任意 MCP 客户端即可使用。

## 配置项

| 变量 | 默认值 | 说明 |
| ---- | ------ | ---- |
| `FEED_HUB_DB` | `feed-hub.db` | SQLite 数据库路径 |
| `LOG_LEVEL` | `info` | 日志级别：`debug`、`info`、`warn`、`error` |
| `FEED_HUB_HTTP_TIMEOUT` | `15s` | 远程订阅源 HTTP 请求超时 |
| `FEED_HUB_USER_AGENT` | `FeedHub/0.1` | 请求 User-Agent |
| `FEED_HUB_MAX_RESPONSE_BYTES` | `10485760` | 最大响应体大小（字节） |
| `FEED_HUB_RETRY_MAX` | `3` | 最大重试次数 |
| `FEED_HUB_RETRY_BASE_DELAY` | `500ms` | 基础退避延迟 |
| `FEED_HUB_RETRY_MAX_DELAY` | `5s` | 最大退避延迟 |
| `FEED_HUB_GLOBAL_RPS` | `5` | 全局每秒请求数 |
| `FEED_HUB_GLOBAL_BURST` | `5` | 全局限流突发值 |
| `FEED_HUB_HOST_RPS` | `2` | 单主机每秒请求数 |
| `FEED_HUB_HOST_BURST` | `2` | 单主机限流突发值 |
| `FEED_HUB_HOST_LIMITER_TTL` | `30m` | 单主机限流缓存 TTL |
| `FEED_HUB_MAX_HOST_LIMITERS` | `1024` | 单主机限流缓存大小上限 |

## MCP 工具

| 工具 | 说明 |
| ---- | ---- |
| `feed_add` | 添加新订阅源 |
| `feed_update` | 更新已有订阅源 |
| `feed_delete` | 删除订阅源 |
| `feed_get` | 按 ID 获取订阅源 |
| `feed_list` | 分页列出订阅源 |
| `feed_fetch` | 获取条目，支持刷新、过滤、去重、分页 |

### feed_add

通过 URL 添加新的订阅源。

```json
{"tool": "feed_add", "input": {"url": "https://example.com/rss"}}
```

响应示例：

```json
{
  "id": "abc123",
  "title": "示例博客",
  "url": "https://example.com/rss",
  "type": "rss",
  "created_at": "2026-04-05T00:00:00Z"
}
```

### feed_list

分页列出所有订阅源。

```json
{"tool": "feed_list", "input": {"page": 1, "page_size": 20}}
```

### feed_fetch

获取订阅源的条目，支持过滤和去重。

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

参数说明：

- `refresh` — 从源站重新拉取（默认 `false`）
- `keyword` — 过滤包含指定关键词的条目
- `regex` — 过滤匹配正则表达式的条目
- `dedup` — 开启去重（默认 `false`）
- `page` / `page_size` — 分页控制

## 支持的订阅格式

- RSS 2.0
- Atom 1.0
- JSON Feed 1.1

## 架构说明

- **手动拉取** — 无内置调度器，需主动调用 `feed_fetch` 更新
- **存储层优化** — 当 `dedup` 和 `regex` 均未指定时，过滤和分页在 SQLite 层执行，性能更优
- **去重与正则** — 在服务层处理，可能需要全量内存扫描

## 项目结构

```
cmd/feed-hub-mcp/    程序入口
internal/
  feed/               订阅源模型和元数据
  store/              SQLite 存储和查询
  fetch/              HTTP 拉取（重试、限流）
  parse/              订阅源解析（gofeat）
  mcp/                MCP 工具处理函数
```
