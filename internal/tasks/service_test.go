package tasks

import (
	"context"
	"testing"
	"time"
)

func TestServiceCreatesDraftAndApprovesWithIssueURL(t *testing.T) {
	store := newMemoryStore()
	service := NewService(store, fixedIssueCreator{url: "https://github.com/hoolawrence/repo_telegram/issues/123"})
	service.now = func() time.Time { return time.Date(2026, 5, 17, 12, 0, 0, 0, time.UTC) }

	task, err := service.CreateDraft(context.Background(), DraftTaskRequest{
		Requester:       "alice",
		SourceChatID:    "chat-1",
		SourceMessageID: "42",
		MessageText:     "Please add ops approval before creating an issue",
	})
	if err != nil {
		t.Fatalf("CreateDraft() error = %v", err)
	}
	if task.Status != StatusPendingOpsReview {
		t.Fatalf("status = %q, want %q", task.Status, StatusPendingOpsReview)
	}
	if task.Priority != PriorityMedium {
		t.Fatalf("priority = %q, want %q", task.Priority, PriorityMedium)
	}

	approved, err := service.Approve(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("Approve() error = %v", err)
	}
	if approved.Status != StatusGitHubIssueCreated {
		t.Fatalf("approved status = %q, want %q", approved.Status, StatusGitHubIssueCreated)
	}
	if approved.GitHubIssueURL == "" {
		t.Fatal("approved task missing github_issue_url")
	}
}

func TestServiceRejectsTask(t *testing.T) {
	store := newMemoryStore()
	service := NewService(store, nil)

	task, err := service.CreateDraft(context.Background(), DraftTaskRequest{
		Requester:       "alice",
		SourceChatID:    "chat-1",
		SourceMessageID: "42",
		MessageText:     "Ship a task card",
	})
	if err != nil {
		t.Fatalf("CreateDraft() error = %v", err)
	}

	rejected, err := service.Reject(context.Background(), task.TaskID)
	if err != nil {
		t.Fatalf("Reject() error = %v", err)
	}
	if rejected.Status != StatusRejected {
		t.Fatalf("status = %q, want %q", rejected.Status, StatusRejected)
	}
}

type fixedIssueCreator struct {
	url string
}

func (f fixedIssueCreator) CreateIssue(context.Context, Task) (string, error) {
	return f.url, nil
}

type memoryStore struct {
	items map[string]Task
}

func newMemoryStore() *memoryStore {
	return &memoryStore{items: make(map[string]Task)}
}

func (m *memoryStore) CreateTask(_ context.Context, task Task) (Task, error) {
	m.items[task.TaskID] = task
	return task, nil
}

func (m *memoryStore) GetTask(_ context.Context, taskID string) (Task, error) {
	task, ok := m.items[taskID]
	if !ok {
		return Task{}, ErrNotFound
	}
	return task, nil
}

func (m *memoryStore) UpdateTask(_ context.Context, task Task) (Task, error) {
	if _, ok := m.items[task.TaskID]; !ok {
		return Task{}, ErrNotFound
	}
	m.items[task.TaskID] = task
	return task, nil
}

func (m *memoryStore) ListTasks(_ context.Context, _ int) ([]Task, error) {
	tasks := make([]Task, 0, len(m.items))
	for _, task := range m.items {
		tasks = append(tasks, task)
	}
	return tasks, nil
}
