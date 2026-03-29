# Reddit JSON Proxy

A lightweight local proxy that fetches subreddit posts from Reddit's JSON API.
Run it on your **home machine** (residential IP) to avoid Reddit's datacenter blocks.

## Quick Start

```bash
# Build (or use the pre-built binary)
go build -o reddit-proxy .

# Run
./reddit-proxy
```

Then open: `http://localhost:8080/r/technology/hot/.json?limit=25`

## Usage

| Endpoint | Description |
|---|---|
| `/r/<sub>/.json` | Default listing (hot) |
| `/r/<sub>/new/.json` | New posts |
| `/r/<sub>/hot/.json?limit=50` | Hot, 50 posts |
| `/r/<sub>/top/.json?t=week&limit=25` | Top this week |
| `/r/<sub>/search/.json?q=keyword&sort=new` | Search |
| `/r/<sub>/comments/<id>/.json` | Post + comments |

### Pagination
Use the `after` query param with the `name` field from the last post:
```
/r/wallstreetbets/hot/.json?limit=25&after=t3_abc123
```

### Query Params
- `limit` — number of posts (max 100, default 25)
- `after` / `before` — pagination cursors
- `t` — time range for `/top/` (hour, day, week, month, year, all)
- `sort` — relevance, hot, top, new (for search)
- `q` — search query
- `type` — sr, link, user (for search)

## Environment Variables

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | Listen port |
| `REDDIT_BASE_URL` | `https://www.reddit.com` | Reddit base URL |
| `REDDIT_COOKIE` | _(none)_ | Optional cookie if Reddit requires auth |

## Running as Background Service

### macOS (launchd)
```bash
# Create ~/Library/LaunchAgents/com.redditproxy.plist
# then: launchctl load ~/Library/LaunchAgents/com.redditproxy.plist
```

### Linux (systemd)
```bash
sudo cp reddit-proxy.service /etc/systemd/system/
sudo systemctl enable reddit-proxy
sudo systemctl start reddit-proxy
```

### Windows
Run as a scheduled task or use NSSM: `nssm install reddit-proxy C:\path\to\reddit-proxy.exe`

## Response Format

The proxy returns pretty-printed JSON matching Reddit's API response format:
```json
{
  "kind": "Listing",
  "data": {
    "after": "t3_xxx",
    "children": [
      {
        "kind": "t3",
        "data": {
          "id": "abc123",
          "title": "Post title",
          "selftext": "Post body",
          "author": "username",
          "score": 1234,
          "num_comments": 56,
          "created_utc": 1711700000.0,
          "url": "https://...",
          "permalink": "/r/sub/comments/abc123/..."
        }
      }
    ]
  }
}
```
