# AGENTS.md

## Project: Plane Discord Reminder

Go cron service. Fetches Plane work items via API, filters unfinished ones, sends formatted Discord reminder via webhook.

### Tech Stack
- **Language:** Go 1.22+
- **Dependencies:** stdlib only (no external packages)
- **Build:** `go build ./cmd/reminder`
- **Deploy:** Single binary + Linux cron, or Docker

### Coding Conventions
- Package structure follows `cmd/` + `internal/` pattern
- Config: env vars only, no config files
- Errors: log and exit non-zero on critical failures
- Logs: `log` package, prefix `[plane-reminder]`
- No external Go dependencies — stdlib HTTP for API calls

### Architecture
```
cmd/reminder/main.go          → Load config, init service, run, handle exit
internal/config/config.go     → Env parsing, validation, defaults
internal/plane/client.go      → Plane REST API client (GET issues)
internal/plane/model.go       → WorkItem struct + state helpers
internal/discord/webhook.go   → Discord webhook POST
internal/reminder/service.go  → Orchestration: fetch → filter → group → send
```

### Feature Modules
Each module has its own `AGENTS.md` with detailed conventions. See:
- `internal/config/AGENTS.md`
- `internal/plane/AGENTS.md`
- `internal/discord/AGENTS.md`
- `internal/reminder/AGENTS.md`
- `cmd/reminder/AGENTS.md`
