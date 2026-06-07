# internal/discord

## Purpose
Send formatted messages to Discord via webhook. Single responsibility: POST JSON to webhook URL.

## Conventions
- Stdlib `net/http` only
- 10-second timeout
- Content-Type: `application/json`
- Success: HTTP 200 or 204
- `SendMessage(webhookURL, message string) error`

## Payload Format

```json
{
  "content": "..."
}
```

Discord webhook message limit: 2000 characters. Messages longer than this will be truncated by Discord. The service does not split messages yet — future enhancement.

## Error Handling
- Marshal failure → wrap error
- HTTP error → wrap with status code
- Non-200/204 response → return error

## Usage

```go
err := discord.SendMessage(webhookURL, message)
```
