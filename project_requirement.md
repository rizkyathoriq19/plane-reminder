# Project Requirement: Plane Work Item Discord Reminder

## 1. Project Overview

This project is a lightweight cron job service that checks unfinished work items from Plane and sends a reminder message to a Discord channel every 12 hours.

The goal is to help the team stay aware of unfinished work items without manually checking Plane every day.

## 2. Project Name

**plane-discord-reminder**

## 3. Objective

Create a small Go-based service that:

- Connects to Plane Cloud using Plane API.
- Fetches work items from a selected workspace/project.
- Filters work items that are not finished.
- Groups the work items by assignee or status.
- Sends a formatted reminder message to a Discord channel.
- Runs automatically every 12 hours using Linux cron or container scheduling.

## 4. Target Users

This project is intended for:

- Project Manager
- Scrum Master
- Backend Developer
- Frontend Developer
- QA Engineer
- Small development team using Plane Cloud Free

Recommended team size:

```text
2–10 members
```

## 5. Problem Statement

Plane Cloud Free does not provide a native feature to send scheduled reminders for unfinished work items to Discord.

The team needs an automated reminder system that sends unfinished work item summaries to a Discord channel every 12 hours.

## 6. Proposed Solution

Build a Go cron job service.

Architecture:

```text
Linux Cron / Scheduler
        ↓
Go Reminder Service
        ↓
Plane API
        ↓
Filter unfinished work items
        ↓
Discord Webhook
        ↓
Discord Channel
```

## 7. Main Features

### 7.1 Fetch Plane Work Items

The service must fetch work items from Plane using the Plane API.

Required filters:

- Workspace
- Project
- Work item state/status
- Assignee
- Due date
- Updated date

### 7.2 Detect Unfinished Work Items

A work item is considered unfinished if its state is not one of:

```text
Done
Completed
Cancelled
Closed
```

The exact finished states must be configurable.

### 7.3 Send Discord Reminder

The service must send a formatted message to a Discord channel using Discord Webhook.

Example message:

```text
📋 Plane Work Item Reminder

Project: PowerApproval
Check Time: 2026-06-05 08:00

Open Work Items: 8

👤 Rizky
• LDAP Authentication - In Progress
• Refresh Token - Todo

👤 Dimas
• Dashboard API - In Review

⚠️ Overdue
• User Role Management - Due: 2026-06-03
```

### 7.4 Run Every 12 Hours

The service must run every 12 hours.

Recommended cron schedule:

```cron
0 8,20 * * * /opt/plane-discord-reminder/plane-discord-reminder
```

This runs at:

```text
08:00
20:00
```

Server timezone should be configured properly.

### 7.5 Environment Configuration

All sensitive and environment-specific values must be stored in environment variables.

Required variables:

```env
PLANE_API_KEY=
PLANE_BASE_URL=https://api.plane.so
PLANE_WORKSPACE_SLUG=
PLANE_PROJECT_ID=
DISCORD_WEBHOOK_URL=
DONE_STATES=Done,Completed,Cancelled,Closed
TIMEZONE=Asia/Jakarta
```

Optional variables:

```env
REMINDER_TITLE=Plane Work Item Reminder
MAX_ITEMS_PER_MESSAGE=30
MENTION_DISCORD_ROLE_ID=
ENABLE_OVERDUE_SECTION=true
ENABLE_ASSIGNEE_GROUPING=true
```

## 8. Functional Requirements

| ID | Requirement | Priority |
|---|---|---|
| FR-001 | The app must read configuration from environment variables. | High |
| FR-002 | The app must call Plane API to retrieve work items. | High |
| FR-003 | The app must filter unfinished work items. | High |
| FR-004 | The app must group work items by assignee. | Medium |
| FR-005 | The app must identify overdue work items. | Medium |
| FR-006 | The app must send a formatted message to Discord webhook. | High |
| FR-007 | The app must support cron execution every 12 hours. | High |
| FR-008 | The app must log success and error messages. | High |
| FR-009 | The app must not expose API keys in logs. | High |
| FR-010 | The app must exit with non-zero code when critical errors happen. | Medium |

## 9. Non-Functional Requirements

| ID | Requirement | Description |
|---|---|---|
| NFR-001 | Lightweight | The app should use low memory and CPU. |
| NFR-002 | Secure | API keys and webhook URLs must not be hardcoded. |
| NFR-003 | Reliable | Failed API calls should be logged clearly. |
| NFR-004 | Maintainable | Code should be simple and easy to modify. |
| NFR-005 | Portable | The app should run on Linux VPS and Docker. |
| NFR-006 | Observable | Logs should explain what the service did. |

## 10. Tech Stack

| Component | Technology |
|---|---|
| Language | Go |
| Scheduler | Linux cron |
| Project Management API | Plane API |
| Notification Channel | Discord Webhook |
| Deployment | VPS or Docker |
| Configuration | Environment variables / `.env` file |

## 11. Suggested Folder Structure

```text
plane-discord-reminder/
├── cmd/
│   └── reminder/
│       └── main.go
├── internal/
│   ├── config/
│   │   └── config.go
│   ├── plane/
│   │   ├── client.go
│   │   └── model.go
│   ├── discord/
│   │   └── webhook.go
│   └── reminder/
│       └── service.go
├── .env.example
├── go.mod
├── go.sum
├── Dockerfile
├── README.md
└── project_requirement.md
```

## 12. Cron Job Requirement

The application should be executable as a single binary.

Example build command:

```bash
go build -o plane-discord-reminder ./cmd/reminder
```

Example cron setup:

```bash
crontab -e
```

Add:

```cron
0 8,20 * * * cd /opt/plane-discord-reminder && ./plane-discord-reminder >> logs/reminder.log 2>&1
```

## 13. Docker Requirement

Docker is optional but recommended for clean deployment.

Example Docker command:

```bash
docker run --rm --env-file .env plane-discord-reminder
```

If running with host cron:

```cron
0 8,20 * * * docker run --rm --env-file /opt/plane-discord-reminder/.env plane-discord-reminder
```

## 14. Discord Message Format

The Discord reminder should include:

- Reminder title
- Project name
- Current date/time
- Total unfinished items
- Work items grouped by assignee
- Overdue items
- Optional Plane work item URL

Example:

```text
📋 Plane Work Item Reminder

Project: PowerApproval
Time: 2026-06-05 08:00 Asia/Jakarta

Total Open Items: 6

👤 Rizky
• LDAP Authentication [In Progress]
• Refresh Token [Todo]

👤 Dimas
• Dashboard API [In Review]

⚠️ Overdue
• Approval Report - Due: 2026-06-03
```

## 15. Error Handling

The app must handle:

| Error Case | Expected Behavior |
|---|---|
| Missing environment variable | Log error and stop |
| Invalid Plane API key | Log error and stop |
| Plane API timeout | Log error and stop |
| Discord webhook failed | Log error and stop |
| No unfinished work items | Send optional "no open items" message or skip |
| Too many work items | Limit message size or split message |

## 16. Security Requirements

- Do not hardcode Plane API key.
- Do not hardcode Discord webhook URL.
- Do not commit `.env` file.
- Use `.env.example` for documentation.
- Mask sensitive values in logs.
- Store secrets securely on VPS.

`.gitignore` must include:

```gitignore
.env
logs/
plane-discord-reminder
```

## 17. Acceptance Criteria

The project is considered complete when:

- The Go app can fetch Plane work items.
- The Go app can detect unfinished work items.
- The Go app can send a Discord message.
- The cron job runs every 12 hours.
- The message appears correctly in the target Discord channel.
- Secrets are stored in environment variables.
- Logs are written for successful and failed runs.

## 18. Future Enhancements

Possible future improvements:

- Mention Discord user based on Plane assignee.
- Mention Discord role for overdue tasks.
- Send separate reminders per project.
- Add daily standup reminder.
- Add weekly sprint report.
- Add support for multiple Plane projects.
- Add dashboard/report summary.
- Deploy using Docker Compose.
- Add GitHub Actions for build and release.

## 19. Recommended First Version Scope

For version 1, keep it simple:

- One Plane workspace.
- One Plane project.
- One Discord channel.
- Run every 12 hours.
- Show unfinished work items.
- Group by assignee.
- Show overdue section.

Avoid adding too many features in the first version.

## 20. Recommended Decision

For a 2–10 member developer team, use:

```text
Go binary + Linux cron + Discord webhook
```

This is simple, cheap, fast, and easy to maintain.
