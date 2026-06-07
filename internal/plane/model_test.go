package plane

import (
	"testing"
	"time"
)

var doneStates = []string{"Done", "Completed", "Cancelled", "Closed"}

func TestWorkItemIsDone(t *testing.T) {
	tests := []struct {
		state    string
		expected bool
	}{
		{"Done", true},
		{"Completed", true},
		{"Cancelled", true},
		{"Closed", true},
		{"In Progress", false},
		{"Todo", false},
		{"In Review", false},
		{"Backlog", false},
		{"", false},
	}

	for _, tt := range tests {
		w := WorkItem{State: tt.state}
		if got := w.IsDone(doneStates); got != tt.expected {
			t.Errorf("IsDone(%q) = %v, want %v", tt.state, got, tt.expected)
		}
	}
}

func TestWorkItemIsDoneEmptyList(t *testing.T) {
	w := WorkItem{State: "Done"}
	if w.IsDone(nil) {
		t.Error("IsDone should return false when doneStates is nil")
	}
	if w.IsDone([]string{}) {
		t.Error("IsDone should return false when doneStates is empty")
	}
}

func TestWorkItemPrimaryAssignee(t *testing.T) {
	w := WorkItem{}
	if got := w.PrimaryAssignee(); got != "Unassigned" {
		t.Errorf("empty assignees = %q, want Unassigned", got)
	}

	w.Assignees = []string{"Rizky"}
	if got := w.PrimaryAssignee(); got != "Rizky" {
		t.Errorf("first = %q, want Rizky", got)
	}

	w.Assignees = []string{"Rizky", "Dimas"}
	if got := w.PrimaryAssignee(); got != "Rizky" {
		t.Errorf("first = %q, want Rizky", got)
	}
}

func TestWorkItemIsOverdue(t *testing.T) {
	now := time.Date(2026, 6, 5, 12, 0, 0, 0, time.UTC)
	pastDate := time.Date(2026, 6, 3, 0, 0, 0, 0, time.UTC)
	futureDate := time.Date(2026, 6, 10, 0, 0, 0, 0, time.UTC)

	w := WorkItem{}
	if w.IsOverdue(now) {
		t.Error("nil DueDate should not be overdue")
	}

	w.DueDate = &pastDate
	if !w.IsOverdue(now) {
		t.Error("past due date should be overdue")
	}

	w.DueDate = &futureDate
	if w.IsOverdue(now) {
		t.Error("future due date should not be overdue")
	}

	tomorrow := time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC)
	w.DueDate = &tomorrow
	if w.IsOverdue(now) {
		t.Error("future date should not be overdue")
	}

	sameTime := now
	w.DueDate = &sameTime
	if w.IsOverdue(now) {
		t.Error("equal date/time should not be overdue")
	}
}
