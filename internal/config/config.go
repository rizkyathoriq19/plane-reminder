package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	PlaneAPIKey          string
	PlaneBaseURL         string
	PlaneAppURL          string
	PlaneWorkspaceSlug   string
	PlaneProjectID       string
	DiscordWebhookURL    string
	DoneStates           []string
	Timezone             string
	ReminderTitle        string
	MaxItemsPerMessage   int
	MentionDiscordRoleID string
	MentionEveryone      bool
	EnableOverdueSection bool
	EnableAssigneeGroup  bool
}

func Load() (*Config, error) {
	c := &Config{}

	c.PlaneAPIKey = requireEnv("PLANE_API_KEY")
	c.PlaneBaseURL = getEnv("PLANE_BASE_URL", "https://api.plane.so")
	c.PlaneAppURL = getEnv("PLANE_APP_URL", "https://app.plane.so")
	c.PlaneWorkspaceSlug = requireEnv("PLANE_WORKSPACE_SLUG")
	c.PlaneProjectID = requireEnv("PLANE_PROJECT_ID")
	c.DiscordWebhookURL = requireEnv("DISCORD_WEBHOOK_URL")

	doneStr := getEnv("DONE_STATES", "Done,Completed,Cancelled,Closed")
	c.DoneStates = splitAndTrim(doneStr, ",")

	c.Timezone = getEnv("TIMEZONE", "Asia/Jakarta")
	c.ReminderTitle = getEnv("REMINDER_TITLE", "Plane Work Item Reminder")

	maxItems, err := parseIntEnv("MAX_ITEMS_PER_MESSAGE", 30)
	if err != nil {
		return nil, fmt.Errorf("invalid MAX_ITEMS_PER_MESSAGE: %w", err)
	}
	c.MaxItemsPerMessage = maxItems

	c.MentionDiscordRoleID = os.Getenv("MENTION_DISCORD_ROLE_ID")
	c.MentionEveryone = getBoolEnv("MENTION_EVERYONE", false)

	c.EnableOverdueSection = getBoolEnv("ENABLE_OVERDUE_SECTION", true)
	c.EnableAssigneeGroup = getBoolEnv("ENABLE_ASSIGNEE_GROUPING", true)

	return c, nil
}

func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		fmt.Fprintf(os.Stderr, "Error: missing required environment variable %s\n", key)
		os.Exit(1)
	}
	return v
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func splitAndTrim(s, sep string) []string {
	parts := strings.Split(s, sep)
	var result []string
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

func parseIntEnv(key string, fallback int) (int, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}
	return strconv.Atoi(v)
}

func getBoolEnv(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return b
}
