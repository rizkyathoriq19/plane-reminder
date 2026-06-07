# internal/reminder

## Purpose
Orchestrator service. Coordinates Plane API fetch, work item filtering, grouping, message formatting, and Discord send.

## Conventions
- `Service` struct holds config + plane client
- `New(cfg) *Service` — constructor
- `Run() error` — single-invocation entry point
- All logging via `log.Printf` with `[plane-reminder]` prefix

## Flow

```
Run()
  ├── Plane.FetchWorkItems()
  ├── filterOpen() — exclude done states
  ├── buildMessage() — format Discord payload
  │   ├── Header (title, project, time, count)
  │   ├── Group by assignee (sorted keys)
  │   ├── Overdue section (if enabled)
  │   └── Optional role mention
  └── discord.SendMessage()
```

## Message Format

```
📋 {title}

Project: {projectID}
Time: {timestamp} {timezone}
Total Open Items: {count}

👤 {assignee}
• {title} [{state}]

⚠️ Overdue
• {title} - Due: {date}
```

## Edge Cases
- No open items → log, skip send, exit 0
- Invalid timezone → fallback UTC
- Unassigned items → "Unassigned" group
- No due date → "No due date" in overdue section
- Empty assignee list → "Unassigned"

## Helpers
- `groupByAssignee()` → `map[string][]WorkItem`
- `sortedKeys()` → sorted assignee names
- `filterOpen()` → exclude done states
- `filterOverdue()` → items with due date before now
