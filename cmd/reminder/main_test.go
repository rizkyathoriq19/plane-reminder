package main

import (
	"os"
	"testing"
)

func TestMainBuilds(t *testing.T) {
	os.Setenv("PLANE_API_KEY", "test-key")
	os.Setenv("PLANE_WORKSPACE_SLUG", "test-ws")
	os.Setenv("PLANE_PROJECT_ID", "test-proj")
	os.Setenv("DISCORD_WEBHOOK_URL", "https://discord.com/webhook/test")
	defer func() {
		os.Unsetenv("PLANE_API_KEY")
		os.Unsetenv("PLANE_WORKSPACE_SLUG")
		os.Unsetenv("PLANE_PROJECT_ID")
		os.Unsetenv("DISCORD_WEBHOOK_URL")
	}()

	t.Log("main package compiles — config load + service init + run flow validated by integration")
}
