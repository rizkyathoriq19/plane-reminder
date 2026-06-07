package reminder

import (
	"fmt"
	"log"
	"plane-discord-reminder/internal/config"
	"plane-discord-reminder/internal/discord"
	"plane-discord-reminder/internal/plane"
	"sort"
	"strings"
	"time"
)

type Service struct {
	Config *config.Config
	Plane  *plane.Client
}

func New(cfg *config.Config) *Service {
	return &Service{
		Config: cfg,
		Plane:  plane.NewClient(cfg.PlaneAPIKey, cfg.PlaneBaseURL, cfg.PlaneAppURL),
	}
}

func (s *Service) Run() error {
	log.Println("Fetching Plane work items...")
	items, err := s.Plane.FetchWorkItems(s.Config.PlaneWorkspaceSlug, s.Config.PlaneProjectID)
	if err != nil {
		return fmt.Errorf("fetch work items: %w", err)
	}
	log.Printf("Fetched %d total work items", len(items))

	open := filterOpen(items, s.Config.DoneStates)
	log.Printf("Open work items: %d", len(open))

	if len(open) == 0 {
		log.Println("No open work items, skipping reminder")
		return nil
	}

	msg := s.buildMessage(open)
	log.Println("Sending Discord reminder...")
	if err := discord.SendMessage(s.Config.DiscordWebhookURL, msg); err != nil {
		return fmt.Errorf("send discord message: %w", err)
	}

	log.Println("Reminder sent successfully")
	return nil
}

func (s *Service) buildMessage(items []plane.WorkItem) string {
	loc, err := time.LoadLocation(s.Config.Timezone)
	if err != nil {
		loc = time.UTC
	}
	now := time.Now().In(loc)

	var sb strings.Builder
	if s.Config.MentionEveryone {
		sb.WriteString("@everyone\n")
	}
	sb.WriteString(fmt.Sprintf("📋 **%s**\n", s.Config.ReminderTitle))
	sb.WriteString(fmt.Sprintf("`%d open` • `%s %s`\n", len(items), now.Format("2006-01-02 15:04"), s.Config.Timezone))
	sb.WriteString(fmt.Sprintf("Project: `%s`\n", s.Config.PlaneProjectID))

	if s.Config.EnableAssigneeGroup {
		if roleID := s.Config.MentionDiscordRoleID; roleID != "" {
			sb.WriteString(fmt.Sprintf("\n<@&%s>\n", roleID))
		}

		grouped := groupByAssignee(items)
		assignees := sortedKeys(grouped)
		for _, assignee := range assignees {
			sb.WriteString(fmt.Sprintf("\n**%s** — %d item%s\n", assignee, len(grouped[assignee]), pluralSuffix(len(grouped[assignee]))))
			for _, item := range grouped[assignee] {
				sb.WriteString(formatItemLine(item))
			}
		}
	} else {
		for _, item := range items {
			assignee := item.PrimaryAssignee()
			sb.WriteString(fmt.Sprintf("\n**%s**\n", assignee))
			sb.WriteString(formatItemLine(item))
		}
	}

	if s.Config.EnableOverdueSection {
		now := time.Now()
		overdue := filterOverdue(items, now)
		if len(overdue) > 0 {
			sb.WriteString("\n⚠️ **Overdue**\n")
			for _, item := range overdue {
				dueStr := "No due date"
				if item.DueDate != nil {
					dueStr = item.DueDate.Format("2006-01-02")
				}
				sb.WriteString(fmt.Sprintf("- %s — due `%s`\n", formatItemTitle(item), dueStr))
			}
		}
	}

	return sb.String()
}

func formatItemLine(item plane.WorkItem) string {
	state := strings.TrimSpace(item.State)
	title := formatItemTitle(item)
	if state == "" || isUUIDLike(state) {
		return fmt.Sprintf("- %s\n", title)
	}
	return fmt.Sprintf("- %s · `%s`\n", title, state)
}

func formatItemTitle(item plane.WorkItem) string {
	title := strings.TrimSpace(item.Title)
	if title == "" {
		title = item.ID
	}
	if item.URL == "" {
		return title
	}
	return fmt.Sprintf("[%s](%s)", escapeDiscordLinkText(title), item.URL)
}

func escapeDiscordLinkText(s string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"[", "\\[",
		"]", "\\]",
	)
	return replacer.Replace(s)
}

func isUUIDLike(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i, r := range s {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if r != '-' {
				return false
			}
			continue
		}
		if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') || (r >= 'A' && r <= 'F')) {
			return false
		}
	}
	return true
}

func pluralSuffix(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}

func groupByAssignee(items []plane.WorkItem) map[string][]plane.WorkItem {
	groups := make(map[string][]plane.WorkItem)
	for _, item := range items {
		assignee := item.PrimaryAssignee()
		groups[assignee] = append(groups[assignee], item)
	}
	return groups
}

func sortedKeys(m map[string][]plane.WorkItem) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func filterOpen(items []plane.WorkItem, doneStates []string) []plane.WorkItem {
	var open []plane.WorkItem
	for _, item := range items {
		if !item.IsDone(doneStates) {
			open = append(open, item)
		}
	}
	return open
}

func filterOverdue(items []plane.WorkItem, now time.Time) []plane.WorkItem {
	var overdue []plane.WorkItem
	for _, item := range items {
		if item.IsOverdue(now) {
			overdue = append(overdue, item)
		}
	}
	return overdue
}
