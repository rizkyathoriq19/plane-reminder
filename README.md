# Plane Discord Reminder

Lightweight Go cron service that fetches unfinished Plane work items and sends a formatted reminder to a Discord channel every 12 hours.

## How It Works

```
Cron (every 12h)
  → Go binary loads env config
    → Plane API: fetch work items
      → Filter: exclude Done/Completed/Cancelled/Closed
        → Group by assignee, flag overdue
          → Discord webhook: formatted message
```

## Quick Start

### 1. Clone and Build

```bash
go build -o plane-discord-reminder ./cmd/reminder
```

### 2. Configure

Copy `.env.example` to `.env` and fill in your values:

```bash
cp .env.example .env
```

Required variables:

| Variable | Description |
|---|---|
| `PLANE_API_KEY` | Plane API key |
| `PLANE_WORKSPACE_SLUG` | Plane workspace slug |
| `PLANE_PROJECT_ID` | Plane project ID |
| `DISCORD_WEBHOOK_URL` | Discord webhook URL |

### 3. Run

```bash
./plane-discord-reminder
```

### 4. Schedule with Cron

```cron
0 8,20 * * * cd /opt/plane-discord-reminder && set -a && . ./.env && set +a && ./plane-discord-reminder >> logs/reminder.log 2>&1
```

Runs at 08:00 and 20:00 daily.

`CRON_SCHEDULE` lives in `.env`:

```env
CRON_SCHEDULE="0 8,20 * * *"
```

Cron timing fields cannot read `.env` directly, so use this value when creating or updating the crontab entry. The cron command still loads `.env` before running the binary.

## Docker

```bash
docker build -t plane-discord-reminder .
docker run --rm --env-file .env plane-discord-reminder
```

## Environment Variables

### Required

| Variable | Default | Description |
|---|---|---|
| `PLANE_API_KEY` | — | Plane API key |
| `PLANE_BASE_URL` | `https://api.plane.so` | Plane API base URL |
| `PLANE_APP_URL` | `https://app.plane.so` | Plane web app URL for Discord links |
| `PLANE_WORKSPACE_SLUG` | — | Plane workspace slug |
| `PLANE_PROJECT_ID` | — | Plane project ID |
| `DISCORD_WEBHOOK_URL` | — | Discord webhook URL |

### Optional

| Variable | Default | Description |
|---|---|---|
| `DONE_STATES` | `Done,Completed,Cancelled,Closed` | States considered finished |
| `TIMEZONE` | `Asia/Jakarta` | Timezone for timestamps |
| `REMINDER_TITLE` | `Plane Work Item Reminder` | Message title |
| `MAX_ITEMS_PER_MESSAGE` | `30` | Max items per message |
| `MENTION_DISCORD_ROLE_ID` | — | Discord role ID to mention |
| `MENTION_EVERYONE` | `false` | Mention `@everyone` before reminder |
| `ENABLE_OVERDUE_SECTION` | `true` | Show overdue section |
| `ENABLE_ASSIGNEE_GROUPING` | `true` | Group items by assignee |

### Deployment

| Variable | Default | Description |
|---|---|---|
| `CRON_SCHEDULE` | `0 8,20 * * *` | Cron schedule for deployment |

## Error Handling

| Error | Behavior |
|---|---|
| Missing env variable | Log error, exit 1 |
| Plane API auth failure | Log error, exit 1 |
| Plane API timeout (30s) | Log error, exit 1 |
| Discord webhook failure | Log error, exit 1 |
| No open work items | Log, exit 0 (skip send) |

## Project Structure

```
cmd/reminder/main.go         — Entry point
internal/
├── config/config.go         — Env parsing and validation
├── plane/
│   ├── client.go            — Plane API HTTP client
│   └── model.go             — WorkItem types and helpers
├── discord/webhook.go       — Discord webhook sender
└── reminder/service.go      — Orchestrator: fetch → filter → group → send
```
