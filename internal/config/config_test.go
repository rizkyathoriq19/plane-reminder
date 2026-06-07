package config

import (
	"os"
	"testing"
)

func TestGetEnv(t *testing.T) {
	os.Unsetenv("TEST_KEY")
	if v := getEnv("TEST_KEY", "fallback"); v != "fallback" {
		t.Errorf("expected fallback, got %s", v)
	}

	os.Setenv("TEST_KEY", "custom")
	if v := getEnv("TEST_KEY", "fallback"); v != "custom" {
		t.Errorf("expected custom, got %s", v)
	}
}

func TestSplitAndTrim(t *testing.T) {
	tests := []struct {
		input    string
		expected []string
	}{
		{"Done,Completed,Cancelled,Closed", []string{"Done", "Completed", "Cancelled", "Closed"}},
		{"Done, Completed ,  Cancelled", []string{"Done", "Completed", "Cancelled"}},
		{"Single", []string{"Single"}},
		{"", nil},
		{" , , ", nil},
	}

	for _, tt := range tests {
		result := splitAndTrim(tt.input, ",")
		if len(result) != len(tt.expected) {
			t.Errorf("splitAndTrim(%q) len = %d, want %d", tt.input, len(result), len(tt.expected))
			continue
		}
		for i, v := range result {
			if v != tt.expected[i] {
				t.Errorf("splitAndTrim(%q)[%d] = %q, want %q", tt.input, i, v, tt.expected[i])
			}
		}
	}
}

func TestParseIntEnv(t *testing.T) {
	os.Unsetenv("INT_KEY")
	v, err := parseIntEnv("INT_KEY", 42)
	if err != nil || v != 42 {
		t.Errorf("expected 42, got %d, err=%v", v, err)
	}

	os.Setenv("INT_KEY", "100")
	v, err = parseIntEnv("INT_KEY", 42)
	if err != nil || v != 100 {
		t.Errorf("expected 100, got %d, err=%v", v, err)
	}

	os.Setenv("INT_KEY", "notanumber")
	_, err = parseIntEnv("INT_KEY", 42)
	if err == nil {
		t.Error("expected error for invalid int")
	}
}

func TestGetBoolEnv(t *testing.T) {
	os.Unsetenv("BOOL_KEY")
	if v := getBoolEnv("BOOL_KEY", true); !v {
		t.Error("expected true fallback")
	}

	os.Setenv("BOOL_KEY", "false")
	if v := getBoolEnv("BOOL_KEY", true); v {
		t.Error("expected false")
	}

	os.Setenv("BOOL_KEY", "invalid")
	if v := getBoolEnv("BOOL_KEY", true); !v {
		t.Error("expected true fallback on invalid")
	}
}

func TestLoad(t *testing.T) {
	os.Setenv("PLANE_API_KEY", "test-api-key")
	os.Setenv("PLANE_WORKSPACE_SLUG", "test-workspace")
	os.Setenv("PLANE_PROJECT_ID", "test-project")
	os.Setenv("DISCORD_WEBHOOK_URL", "https://discord.com/webhook/test")
	defer func() {
		os.Unsetenv("PLANE_API_KEY")
		os.Unsetenv("PLANE_WORKSPACE_SLUG")
		os.Unsetenv("PLANE_PROJECT_ID")
		os.Unsetenv("DISCORD_WEBHOOK_URL")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.PlaneAPIKey != "test-api-key" {
		t.Errorf("PlaneAPIKey = %s", cfg.PlaneAPIKey)
	}
	if cfg.PlaneBaseURL != "https://api.plane.so" {
		t.Errorf("PlaneBaseURL = %s", cfg.PlaneBaseURL)
	}
	if cfg.PlaneAppURL != "https://app.plane.so" {
		t.Errorf("PlaneAppURL = %s", cfg.PlaneAppURL)
	}
	if cfg.PlaneWorkspaceSlug != "test-workspace" {
		t.Errorf("PlaneWorkspaceSlug = %s", cfg.PlaneWorkspaceSlug)
	}
	if cfg.PlaneProjectID != "test-project" {
		t.Errorf("PlaneProjectID = %s", cfg.PlaneProjectID)
	}
	if cfg.DiscordWebhookURL != "https://discord.com/webhook/test" {
		t.Errorf("DiscordWebhookURL = %s", cfg.DiscordWebhookURL)
	}
	if len(cfg.DoneStates) != 4 {
		t.Errorf("DoneStates len = %d, want 4", len(cfg.DoneStates))
	}
	if cfg.Timezone != "Asia/Jakarta" {
		t.Errorf("Timezone = %s", cfg.Timezone)
	}
	if cfg.ReminderTitle != "Plane Work Item Reminder" {
		t.Errorf("ReminderTitle = %s", cfg.ReminderTitle)
	}
	if cfg.MaxItemsPerMessage != 30 {
		t.Errorf("MaxItemsPerMessage = %d", cfg.MaxItemsPerMessage)
	}
	if !cfg.EnableOverdueSection {
		t.Error("EnableOverdueSection should be true by default")
	}
	if !cfg.EnableAssigneeGroup {
		t.Error("EnableAssigneeGroup should be true by default")
	}
	if cfg.MentionEveryone {
		t.Error("MentionEveryone should be false by default")
	}
}

func TestLoadCustomValues(t *testing.T) {
	os.Setenv("PLANE_API_KEY", "key")
	os.Setenv("PLANE_WORKSPACE_SLUG", "ws")
	os.Setenv("PLANE_PROJECT_ID", "proj")
	os.Setenv("DISCORD_WEBHOOK_URL", "url")
	os.Setenv("PLANE_BASE_URL", "https://custom.plane.io")
	os.Setenv("PLANE_APP_URL", "https://app.custom.plane.io")
	os.Setenv("DONE_STATES", "Done,Closed")
	os.Setenv("TIMEZONE", "UTC")
	os.Setenv("REMINDER_TITLE", "Custom Title")
	os.Setenv("MAX_ITEMS_PER_MESSAGE", "50")
	os.Setenv("MENTION_DISCORD_ROLE_ID", "12345")
	os.Setenv("MENTION_EVERYONE", "true")
	os.Setenv("ENABLE_OVERDUE_SECTION", "false")
	os.Setenv("ENABLE_ASSIGNEE_GROUPING", "false")
	defer func() {
		for _, k := range []string{
			"PLANE_API_KEY", "PLANE_WORKSPACE_SLUG", "PLANE_PROJECT_ID",
			"DISCORD_WEBHOOK_URL", "PLANE_BASE_URL", "PLANE_APP_URL", "DONE_STATES",
			"TIMEZONE", "REMINDER_TITLE", "MAX_ITEMS_PER_MESSAGE",
			"MENTION_DISCORD_ROLE_ID", "MENTION_EVERYONE", "ENABLE_OVERDUE_SECTION", "ENABLE_ASSIGNEE_GROUPING",
		} {
			os.Unsetenv(k)
		}
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if cfg.PlaneBaseURL != "https://custom.plane.io" {
		t.Errorf("PlaneBaseURL = %s", cfg.PlaneBaseURL)
	}
	if cfg.PlaneAppURL != "https://app.custom.plane.io" {
		t.Errorf("PlaneAppURL = %s", cfg.PlaneAppURL)
	}
	if len(cfg.DoneStates) != 2 {
		t.Errorf("DoneStates len = %d, want 2", len(cfg.DoneStates))
	}
	if cfg.Timezone != "UTC" {
		t.Errorf("Timezone = %s", cfg.Timezone)
	}
	if cfg.ReminderTitle != "Custom Title" {
		t.Errorf("ReminderTitle = %s", cfg.ReminderTitle)
	}
	if cfg.MaxItemsPerMessage != 50 {
		t.Errorf("MaxItemsPerMessage = %d", cfg.MaxItemsPerMessage)
	}
	if cfg.MentionDiscordRoleID != "12345" {
		t.Errorf("MentionDiscordRoleID = %s", cfg.MentionDiscordRoleID)
	}
	if !cfg.MentionEveryone {
		t.Error("MentionEveryone should be true")
	}
	if cfg.EnableOverdueSection {
		t.Error("EnableOverdueSection should be false")
	}
	if cfg.EnableAssigneeGroup {
		t.Error("EnableAssigneeGroup should be false")
	}
}
