package github

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/hoolawrence/tark-workflow-server/internal/config"
	"github.com/hoolawrence/tark-workflow-server/internal/tasks"
)

type IssueCreator struct {
	cfg    config.GitHubConfig
	client *http.Client
}

func NewIssueCreator(cfg config.GitHubConfig) *IssueCreator {
	return &IssueCreator{
		cfg: cfg,
		client: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func (c *IssueCreator) CreateIssue(ctx context.Context, task tasks.Task) (string, error) {
	if c.cfg.DryRun || c.cfg.Token == "" {
		return fmt.Sprintf("https://github.com/%s/%s/issues/dry-run-%s", c.cfg.Owner, c.cfg.Repo, task.TaskID), nil
	}

	body := map[string]any{
		"title":  task.Title,
		"body":   issueBody(task),
		"labels": []string{"tark", "ai-task", string(task.Priority)},
	}
	payload, err := json.Marshal(body)
	if err != nil {
		return "", err
	}

	url := fmt.Sprintf("%s/repos/%s/%s/issues", strings.TrimRight(c.cfg.APIBase, "/"), c.cfg.Owner, c.cfg.Repo)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.Token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	resp, err := c.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var response struct {
		HTMLURL string `json:"html_url"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("github returned %d: %s", resp.StatusCode, response.Message)
	}
	if response.HTMLURL == "" {
		return "", fmt.Errorf("github response missing html_url")
	}
	return response.HTMLURL, nil
}

func issueBody(task tasks.Task) string {
	return fmt.Sprintf(`## Description

%s

## Source

- Requester: %s
- Source chat: %s
- Source message: %s
- Priority: %s
- Assigned role: %s
- Tark task: %s
`, task.Description, task.Requester, task.SourceChatID, task.SourceMessageID, task.Priority, task.AssignedRole, task.TaskID)
}
