# cmd/reminder

## Purpose
Application entry point. Load config, init reminder service, run, handle exit codes.

## Conventions
- `log` package with prefix `[plane-reminder]`
- `log.SetOutput(os.Stdout)` — all output to stdout
- `log.SetFlags(log.LstdFlags | log.Lmsgprefix)` — timestamped logs
- Exit 0 on success, exit 1 on error

## Flow

```go
func main() {
    // 1. Setup logger
    log.SetOutput(os.Stdout)
    log.SetPrefix("[plane-reminder] ")

    // 2. Load config (exits on missing required)
    cfg, err := config.Load()
    if err != nil { os.Exit(1) }

    // 3. Run service
    svc := reminder.New(cfg)
    if err := svc.Run(); err != nil {
        log.Printf("Error: %v", err)
        os.Exit(1)
    }
}
```

## Cron Compatibility
- Single invocation does full run — no daemon, no loop
- Cron-friendly: `0 8,20 * * * cd /opt/plane-discord-reminder && ./plane-discord-reminder`

## Build

```bash
go build -o plane-discord-reminder ./cmd/reminder
```

No external dependencies. Single static binary.
