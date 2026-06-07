package plane

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchWorkItems(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/workspaces/test-ws/projects/test-proj/work-items/" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if r.Header.Get("X-API-Key") != "test-key" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Write([]byte(`{
			"results": [
				{
					"id": "issue-1",
					"name": "Fix login bug",
					"state": {"name": "In Progress"},
					"assignees": [{"display_name": "Rizky"}],
					"updated_at": "2026-06-05T10:00:00Z"
				},
				{
					"id": "issue-2",
					"name": "Write docs",
					"state": {"name": "Todo"},
					"assignees": [{"display_name": "Dimas"}],
					"updated_at": "2026-06-05T09:00:00Z"
				},
				{
					"id": "issue-3",
					"name": "Done task",
					"state": {"name": "Done"},
					"assignees": [{"display_name": "Rizky"}],
					"updated_at": "2026-06-04T08:00:00Z"
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient("test-key", server.URL, "https://app.plane.so")
	items, err := client.FetchWorkItems("test-ws", "test-proj")
	if err != nil {
		t.Fatalf("FetchWorkItems error: %v", err)
	}

	if len(items) != 3 {
		t.Fatalf("expected 3 items, got %d", len(items))
	}

	if items[0].ID != "issue-1" {
		t.Errorf("items[0].ID = %s, want issue-1", items[0].ID)
	}
	if items[0].Title != "Fix login bug" {
		t.Errorf("items[0].Title = %s", items[0].Title)
	}
	if items[0].State != "In Progress" {
		t.Errorf("items[0].State = %s", items[0].State)
	}
	if len(items[0].Assignees) != 1 || items[0].Assignees[0] != "Rizky" {
		t.Errorf("items[0].Assignees = %v", items[0].Assignees)
	}
	if items[0].URL == "" {
		t.Error("item URL should not be empty")
	}
	if items[0].URL != "https://app.plane.so/test-ws/projects/test-proj/issues/issue-1" {
		t.Errorf("item URL = %s", items[0].URL)
	}
}

func TestFetchWorkItemsAuthError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer server.Close()

	client := NewClient("wrong-key", server.URL, "https://app.plane.so")
	_, err := client.FetchWorkItems("test-ws", "test-proj")
	if err == nil {
		t.Error("expected error for 401")
	}
}

func TestFetchWorkItemsServerError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	client := NewClient("test-key", server.URL, "https://app.plane.so")
	_, err := client.FetchWorkItems("test-ws", "test-proj")
	if err == nil {
		t.Error("expected error for 500")
	}
}

func TestFetchWorkItemsBadJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("not json"))
	}))
	defer server.Close()

	client := NewClient("test-key", server.URL, "https://app.plane.so")
	_, err := client.FetchWorkItems("test-ws", "test-proj")
	if err == nil {
		t.Error("expected error for bad JSON")
	}
}

func TestFetchWorkItemsWithDates(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{
			"results": [
				{
					"id": "issue-1",
					"name": "Overdue task",
					"state": "In Progress",
					"target_date": "2026-06-03",
					"updated_at": "2026-06-05T10:00:00Z"
				}
			]
		}`))
	}))
	defer server.Close()

	client := NewClient("test-key", server.URL, "https://app.plane.so")
	items, err := client.FetchWorkItems("test-ws", "test-proj")
	if err != nil {
		t.Fatalf("FetchWorkItems error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}

	if items[0].DueDate == nil {
		t.Error("expected DueDate to be set")
	} else if items[0].DueDate.Format("2006-01-02") != "2026-06-03" {
		t.Errorf("DueDate = %s", items[0].DueDate.Format("2006-01-02"))
	}
}

func TestFetchWorkItemsConnectionError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	serverURL := server.URL
	server.Close()

	client := NewClient("test-key", serverURL, "https://app.plane.so")
	_, err := client.FetchWorkItems("test-ws", "test-proj")
	if err == nil {
		t.Error("expected connection error to closed server")
	}
}
