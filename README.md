# Nginx Log Monitor

Go utility that tails an Nginx access log, detects HTTP 5xx responses, and sends
rate-limited Discord webhook alerts with rich embed metadata.

## Features

- Parses standard Nginx combined access log lines.
- Detects `500-599` status codes.
- Sends Discord rich embeds containing status, request, client IP, timestamp,
  user agent, and raw log context.
- Limits alerts per request path with both a sliding window and cooldown.
- Keeps parsing when Discord requests fail.
- Handles log rotation and truncation without crashing.
- Reads configuration from environment variables or a local `.env` file.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `DISCORD_WEBHOOK_URL` | required | Discord webhook endpoint. |
| `NGINX_LOG_PATH` | `/var/log/nginx/access.log` | Access log to follow. |
| `ALERT_LIMIT_PER_WINDOW` | `5` | Maximum alerts per path per window. |
| `ALERT_WINDOW_SECONDS` | `60` | Sliding window length. |
| `ALERT_COOLDOWN_SECONDS` | `10` | Minimum seconds between alerts for the same path. |
| `POLL_INTERVAL_SECONDS` | `1` | File polling interval. |

Example `.env`:

```env
DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/...
NGINX_LOG_PATH=/var/log/nginx/access.log
ALERT_LIMIT_PER_WINDOW=5
ALERT_WINDOW_SECONDS=60
ALERT_COOLDOWN_SECONDS=10
```

## Usage

```bash
touch test_access.log
export DISCORD_WEBHOOK_URL=https://discord.com/api/webhooks/...
export NGINX_LOG_PATH=./test_access.log
go run ./cmd/nginx-log-monitor
```

In another terminal, simulate a 502 response:

```bash
echo '127.0.0.1 - - [10/Oct/2023:13:55:36 +0000] "POST /api/v1/payment HTTP/1.1" 502 150 "-" "Mozilla/5.0"' >> test_access.log
```

## Tests

```bash
go test ./...
```
