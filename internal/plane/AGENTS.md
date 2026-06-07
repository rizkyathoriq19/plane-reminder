# internal/plane

## Purpose
Plane REST API client and data models. Fetch work items from Plane, model their state.

## Conventions
- Stdlib `net/http` only — no external HTTP clients
- 30-second timeout on HTTP client
- API key passed via `x-api-key` header
- Base URL configurable, default `https://api.plane.so`

## Files

### model.go
- `WorkItem` struct — mirrors Plane issue response
- `IsDone(doneStates []string) bool` — checks if state is in done list
- `IsOverdue(now time.Time) bool` — due date before now
- `PrimaryAssignee() string` — first assignee or "Unassigned"

### client.go
- `Client` struct — holds API key, base URL, HTTP client
- `NewClient(apiKey, baseURL) *Client`
- `FetchWorkItems(workspaceSlug, projectID string) ([]WorkItem, error)`

## API Endpoint

```
GET {baseURL}/api/workspaces/{workspaceSlug}/projects/{projectID}/issues/
```

## Error Handling
- Request creation failure → wrap error
- HTTP error → wrap with status code
- JSON decode failure → wrap error
- Date parse failure → skip field, keep zero value

## Response Parsing
- `target_date` — `2006-01-02` format, nullable
- `updated_at` — RFC3339 format
- `assignee_display_names` — array of strings
- `url` — constructed from base URL + slugs
