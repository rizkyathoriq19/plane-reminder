package plane

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

type Client struct {
	apiKey  string
	baseURL string
	appURL  string
	http    *http.Client
}

type issueResponse struct {
	Results []struct {
		ID         string        `json:"id"`
		Name       string        `json:"name"`
		State      stateName     `json:"state"`
		Assignees  assigneeNames `json:"assignees"`
		TargetDate *string       `json:"target_date"`
		UpdatedAt  string        `json:"updated_at"`
	} `json:"results"`
}

type stateName string

func (s *stateName) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err == nil {
		*s = stateName(name)
		return nil
	}

	var state struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(data, &state); err != nil {
		return err
	}
	*s = stateName(state.Name)
	return nil
}

type assigneeNames []string

func (a *assigneeNames) UnmarshalJSON(data []byte) error {
	var names []string
	if err := json.Unmarshal(data, &names); err == nil {
		*a = names
		return nil
	}

	var assignees []struct {
		DisplayName string `json:"display_name"`
		Name        string `json:"name"`
		FirstName   string `json:"first_name"`
		LastName    string `json:"last_name"`
		Email       string `json:"email"`
	}
	if err := json.Unmarshal(data, &assignees); err != nil {
		return err
	}

	names = make([]string, 0, len(assignees))
	for _, assignee := range assignees {
		name := assignee.DisplayName
		if name == "" {
			name = assignee.Name
		}
		if name == "" {
			name = strings.TrimSpace(assignee.FirstName + " " + assignee.LastName)
		}
		if name == "" {
			name = assignee.Email
		}
		if name != "" {
			names = append(names, name)
		}
	}

	*a = names
	return nil
}

func NewClient(apiKey, baseURL, appURL string) *Client {
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		appURL:  appURL,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) FetchWorkItems(workspaceSlug, projectID string) ([]WorkItem, error) {
	url := fmt.Sprintf("%s/api/v1/workspaces/%s/projects/%s/work-items/?per_page=100&expand=assignees", strings.TrimRight(c.baseURL, "/"), workspaceSlug, projectID)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}
	req.Header.Set("X-API-Key", c.apiKey)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("plane API request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plane API returned status %d: %s", resp.StatusCode, responsePreview(body))
	}

	var issueResp issueResponse
	if err := json.Unmarshal(body, &issueResp); err != nil {
		contentType := resp.Header.Get("Content-Type")
		return nil, fmt.Errorf("decode response from %s failed: content-type=%q preview=%q: %w", url, contentType, responsePreview(body), err)
	}

	items := make([]WorkItem, 0, len(issueResp.Results))
	for _, r := range issueResp.Results {
		item := WorkItem{
			ID:        r.ID,
			Title:     r.Name,
			State:     string(r.State),
			Assignees: r.Assignees,
			URL:       fmt.Sprintf("%s/%s/projects/%s/issues/%s", strings.TrimRight(c.appURL, "/"), workspaceSlug, projectID, r.ID),
		}
		if t, err := time.Parse(time.RFC3339, r.UpdatedAt); err == nil {
			item.UpdatedAt = t
		}
		if r.TargetDate != nil && *r.TargetDate != "" {
			if t, err := time.Parse("2006-01-02", *r.TargetDate); err == nil {
				item.DueDate = &t
			}
		}
		items = append(items, item)
	}

	return items, nil
}

func responsePreview(body []byte) string {
	const maxPreviewLen = 200

	preview := string(body)
	preview = strings.Join(strings.Fields(preview), " ")
	if len(preview) > maxPreviewLen {
		preview = preview[:maxPreviewLen] + "..."
	}
	return preview
}
