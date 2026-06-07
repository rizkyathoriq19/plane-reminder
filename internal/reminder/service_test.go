package reminder

import (
	"plane-discord-reminder/internal/config"
	"plane-discord-reminder/internal/plane"
	"strings"
	"testing"
	"time"
)

var doneStates = []string{"Done", "Completed", "Cancelled", "Closed"}

func makeItem(id, name, state, assignee string) plane.WorkItem {
	assignees := []string{}
	if assignee != "" {
		assignees = []string{assignee}
	}
	return plane.WorkItem{
		ID:        id,
		Title:     name,
		State:     state,
		Assignees: assignees,
	}
}

func makeLinkedItem(id, name, state, assignee, url string) plane.WorkItem {
	item := makeItem(id, name, state, assignee)
	item.URL = url
	return item
}

func makeItemWithDueDate(id, name, state, assignee string, dueDate time.Time) plane.WorkItem {
	item := makeItem(id, name, state, assignee)
	item.DueDate = &dueDate
	return item
}

func TestFilterOpen(t *testing.T) {
	items := []plane.WorkItem{
		makeItem("1", "Bug fix", "In Progress", "Rizky"),
		makeItem("2", "Done task", "Done", "Rizky"),
		makeItem("3", "Write docs", "Todo", "Dimas"),
		makeItem("4", "Closed item", "Closed", "Rizky"),
		makeItem("5", "Review PR", "In Review", "Dimas"),
	}

	open := filterOpen(items, doneStates)
	if len(open) != 3 {
		t.Fatalf("expected 3 open items, got %d", len(open))
	}
	for _, item := range open {
		if item.IsDone(doneStates) {
			t.Errorf("%s should not be in open list", item.Title)
		}
	}
}

func TestFilterOpenEmpty(t *testing.T) {
	open := filterOpen(nil, doneStates)
	if len(open) != 0 {
		t.Errorf("expected 0, got %d", len(open))
	}
}

func TestFilterOverdue(t *testing.T) {
	now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
	pastDate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	futureDate := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)

	items := []plane.WorkItem{
		makeItemWithDueDate("1", "Overdue task", "In Progress", "Rizky", pastDate),
		makeItemWithDueDate("2", "Future task", "Todo", "Dimas", futureDate),
		makeItem("3", "No due date", "In Review", "Rizky"),
	}

	overdue := filterOverdue(items, now)
	if len(overdue) != 1 {
		t.Fatalf("expected 1 overdue, got %d", len(overdue))
	}
	if overdue[0].Title != "Overdue task" {
		t.Errorf("expected 'Overdue task', got %q", overdue[0].Title)
	}
}

func TestGroupByAssignee(t *testing.T) {
	items := []plane.WorkItem{
		makeItem("1", "Task A", "In Progress", "Rizky"),
		makeItem("2", "Task B", "Todo", "Rizky"),
		makeItem("3", "Task C", "In Review", "Dimas"),
		makeItem("4", "Task D", "Todo", ""),
	}

	groups := groupByAssignee(items)
	if len(groups) != 3 {
		t.Fatalf("expected 3 groups, got %d", len(groups))
	}
	if len(groups["Rizky"]) != 2 {
		t.Errorf("Rizky group size = %d, want 2", len(groups["Rizky"]))
	}
	if len(groups["Dimas"]) != 1 {
		t.Errorf("Dimas group size = %d, want 1", len(groups["Dimas"]))
	}
	if len(groups["Unassigned"]) != 1 {
		t.Errorf("Unassigned group size = %d, want 1", len(groups["Unassigned"]))
	}
}

func TestSortedKeys(t *testing.T) {
	m := map[string][]plane.WorkItem{
		"Dimas": {},
		"Rizky": {},
		"Arif":  {},
	}
	keys := sortedKeys(m)
	if len(keys) != 3 {
		t.Fatalf("expected 3 keys, got %d", len(keys))
	}
	if keys[0] != "Arif" || keys[1] != "Dimas" || keys[2] != "Rizky" {
		t.Errorf("keys not sorted: %v", keys)
	}
}

func testConfig() *config.Config {
	return &config.Config{
		ReminderTitle:        "Plane Work Item Reminder",
		PlaneProjectID:       "test-project",
		Timezone:             "Asia/Jakarta",
		DoneStates:           []string{"Done", "Completed", "Cancelled", "Closed"},
		EnableOverdueSection: true,
		EnableAssigneeGroup:  true,
		MentionDiscordRoleID: "",
		MentionEveryone:      false,
	}
}

func TestBuildMessage(t *testing.T) {
	svc := New(testConfig())

	pastDate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	items := []plane.WorkItem{
		makeItem("1", "LDAP Auth", "In Progress", "Rizky"),
		makeItem("2", "Refresh Token", "Todo", "Rizky"),
		makeItem("3", "Dashboard API", "In Review", "Dimas"),
		makeItemWithDueDate("4", "User Role Mgmt", "Todo", "Dimas", pastDate),
	}

	msg := svc.buildMessage(items)

	checks := []string{
		"Plane Work Item Reminder",
		"`4 open`",
		"Project: `test-project`",
		"Rizky",
		"LDAP Auth · `In Progress`",
		"Refresh Token · `Todo`",
		"Dimas",
		"Dashboard API · `In Review`",
		"User Role Mgmt · `Todo`",
		"⚠️ **Overdue**",
		"User Role Mgmt — due `2026-06-01`",
	}

	for _, check := range checks {
		if !strings.Contains(msg, check) {
			t.Errorf("message missing: %q", check)
		}
	}
}

func TestBuildMessageNoOverdue(t *testing.T) {
	cfg := testConfig()
	cfg.EnableOverdueSection = true
	svc := New(cfg)

	items := []plane.WorkItem{
		makeItem("1", "Task", "Todo", "Rizky"),
	}
	msg := svc.buildMessage(items)
	if strings.Contains(msg, "⚠️ Overdue") {
		t.Error("message should not have overdue section when no overdue items")
	}
}

func TestBuildMessageOverdueDisabled(t *testing.T) {
	cfg := testConfig()
	cfg.EnableOverdueSection = false
	svc := New(cfg)

	pastDate := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	items := []plane.WorkItem{
		makeItemWithDueDate("1", "Late task", "Todo", "Rizky", pastDate),
	}
	msg := svc.buildMessage(items)
	if strings.Contains(msg, "⚠️ Overdue") {
		t.Error("overdue section disabled, should not appear")
	}
}

func TestBuildMessageNoAssigneeGroup(t *testing.T) {
	cfg := testConfig()
	cfg.EnableAssigneeGroup = false
	svc := New(cfg)

	items := []plane.WorkItem{
		makeItem("1", "Task", "In Progress", "Rizky"),
	}
	msg := svc.buildMessage(items)
	if !strings.Contains(msg, "Task · `In Progress`") {
		t.Error("should show item state")
	}
}

func TestBuildMessageSuppressesUUIDState(t *testing.T) {
	svc := New(testConfig())

	items := []plane.WorkItem{
		makeItem("1", "Task with UUID state", "55617820-52bb-4924-a7a7-94424d98c8b4", "Rizky"),
	}
	msg := svc.buildMessage(items)

	if strings.Contains(msg, "55617820-52bb-4924-a7a7-94424d98c8b4") {
		t.Error("message should not show UUID-like state")
	}
	if !strings.Contains(msg, "- Task with UUID state") {
		t.Error("message should show item title")
	}
}

func TestBuildMessageLinksWorkItems(t *testing.T) {
	svc := New(testConfig())

	items := []plane.WorkItem{
		makeLinkedItem(
			"1",
			"[DEV] Create API Call Log",
			"Todo",
			"Rizky",
			"https://app.plane.so/ws/projects/proj/issues/1",
		),
	}
	msg := svc.buildMessage(items)

	if !strings.Contains(msg, `[\[DEV\] Create API Call Log](https://app.plane.so/ws/projects/proj/issues/1)`) {
		t.Errorf("message missing linked work item: %s", msg)
	}
}

func TestBuildMessageWithRoleMention(t *testing.T) {
	cfg := testConfig()
	cfg.MentionDiscordRoleID = "12345"
	svc := New(cfg)

	items := []plane.WorkItem{
		makeItem("1", "Task", "Todo", "Rizky"),
	}
	msg := svc.buildMessage(items)
	if !strings.Contains(msg, "<@&12345>") {
		t.Error("message missing role mention")
	}
}

func TestBuildMessageWithEveryoneMention(t *testing.T) {
	cfg := testConfig()
	cfg.MentionEveryone = true
	svc := New(cfg)

	items := []plane.WorkItem{
		makeItem("1", "Task", "Todo", "Rizky"),
	}
	msg := svc.buildMessage(items)

	if !strings.HasPrefix(msg, "@everyone\n") {
		t.Error("message should start with @everyone mention")
	}
}
