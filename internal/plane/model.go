package plane

import "time"

type WorkItem struct {
	ID        string    `json:"id"`
	Title     string    `json:"name"`
	State     string    `json:"state"`
	Assignees []string  `json:"assignee_display_names"`
	DueDate   *time.Time `json:"target_date"`
	UpdatedAt time.Time  `json:"updated_at"`
	URL       string    `json:"url"`
}

func (w WorkItem) IsDone(doneStates []string) bool {
	for _, s := range doneStates {
		if w.State == s {
			return true
		}
	}
	return false
}

func (w WorkItem) IsOverdue(now time.Time) bool {
	if w.DueDate == nil {
		return false
	}
	return w.DueDate.Before(now) && !w.IsDone([]string{})
}

func (w WorkItem) PrimaryAssignee() string {
	if len(w.Assignees) == 0 {
		return "Unassigned"
	}
	return w.Assignees[0]
}
