# internal/config

## Purpose
Parse and validate all environment variables. Return a `Config` struct or fail.

## Conventions
- `requireEnv(key)` — exit 1 if missing
- `getEnv(key, fallback)` — return fallback if unset
- No config files, no CLI flags. Env only.
- All types: `string`, `[]string`, `int`, `bool`
- API keys masked in error messages

## Config Struct

```go
type Config struct {
    PlaneAPIKey          string
    PlaneBaseURL         string
    PlaneWorkspaceSlug   string
    PlaneProjectID       string
    DiscordWebhookURL    string
    DoneStates           []string
    Timezone             string
    ReminderTitle        string
    MaxItemsPerMessage   int
    MentionDiscordRoleID string
    EnableOverdueSection bool
    EnableAssigneeGroup  bool
}
```

## Required Env Vars
- `PLANE_API_KEY`
- `PLANE_WORKSPACE_SLUG`
- `PLANE_PROJECT_ID`
- `DISCORD_WEBHOOK_URL`

## Defaults
- `PLANE_BASE_URL` → `https://api.plane.so`
- `DONE_STATES` → `Done,Completed,Cancelled,Closed`
- `TIMEZONE` → `Asia/Jakarta`
- `REMINDER_TITLE` → `Plane Work Item Reminder`
- `MAX_ITEMS_PER_MESSAGE` → `30`
- `ENABLE_OVERDUE_SECTION` → `true`
- `ENABLE_ASSIGNEE_GROUPING` → `true`

## Validation
- Missing required → `fmt.Fprintf(os.Stderr, ...)` + `os.Exit(1)`
- Invalid int → return error (caller exits)
- Invalid bool → fallback to default
- Invalid timezone → fallback to UTC in service layer
