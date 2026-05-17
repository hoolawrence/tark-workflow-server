package tasks

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"
)

type IssueCreator interface {
	CreateIssue(ctx context.Context, task Task) (string, error)
}

type Service struct {
	store        Store
	issueCreator IssueCreator
	now          func() time.Time
}

func NewService(store Store, issueCreator IssueCreator) *Service {
	return &Service{
		store:        store,
		issueCreator: issueCreator,
		now:          time.Now,
	}
}

func (s *Service) CreateDraft(ctx context.Context, req DraftTaskRequest) (Task, error) {
	now := s.now().UTC()
	task := Task{
		TaskID:          newTaskID(),
		Title:           normalizeTitle(req.Title, req.MessageText),
		Description:     normalizeDescription(req.Description, req.MessageText),
		Requester:       fallback(req.Requester, "unknown"),
		SourceChatID:    req.SourceChatID,
		SourceMessageID: req.SourceMessageID,
		Priority:        normalizePriority(req.Priority),
		Status:          StatusPendingOpsReview,
		AssignedRole:    RoleOps,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if task.SourceChatID == "" || task.SourceMessageID == "" {
		return Task{}, errors.New("source_chat_id and source_message_id are required")
	}
	return s.store.CreateTask(ctx, task)
}

func (s *Service) GetTask(ctx context.Context, taskID string) (Task, error) {
	return s.store.GetTask(ctx, taskID)
}

func (s *Service) ListTasks(ctx context.Context, limit int) ([]Task, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	return s.store.ListTasks(ctx, limit)
}

func (s *Service) Approve(ctx context.Context, taskID string) (Task, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Task{}, err
	}
	if task.Status == StatusRejected {
		return Task{}, errors.New("rejected task cannot be approved")
	}

	task.Status = StatusApproved
	task.UpdatedAt = s.now().UTC()

	if s.issueCreator != nil {
		issueURL, err := s.issueCreator.CreateIssue(ctx, task)
		if err != nil {
			return Task{}, fmt.Errorf("create github issue: %w", err)
		}
		task.GitHubIssueURL = issueURL
		task.Status = StatusGitHubIssueCreated
		task.UpdatedAt = s.now().UTC()
	}
	return s.store.UpdateTask(ctx, task)
}

func (s *Service) Reject(ctx context.Context, taskID string) (Task, error) {
	task, err := s.store.GetTask(ctx, taskID)
	if err != nil {
		return Task{}, err
	}
	task.Status = StatusRejected
	task.UpdatedAt = s.now().UTC()
	return s.store.UpdateTask(ctx, task)
}

func normalizePriority(priority Priority) Priority {
	switch priority {
	case PriorityLow, PriorityMedium, PriorityHigh, PriorityUrgent:
		return priority
	default:
		return PriorityMedium
	}
}

func normalizeTitle(title string, messageText string) string {
	title = strings.TrimSpace(title)
	if title != "" {
		return title
	}
	text := strings.TrimSpace(messageText)
	if text == "" {
		return "Untitled AI task"
	}
	runes := []rune(text)
	if len(runes) > 48 {
		return string(runes[:48]) + "..."
	}
	return text
}

func normalizeDescription(description string, messageText string) string {
	description = strings.TrimSpace(description)
	if description != "" {
		return description
	}
	messageText = strings.TrimSpace(messageText)
	if messageText == "" {
		return "Created from a Telegram message."
	}
	return messageText
}

func fallback(value string, fallbackValue string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallbackValue
	}
	return value
}

func newTaskID() string {
	var bytes [8]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return fmt.Sprintf("task_%d", time.Now().UnixNano())
	}
	return "task_" + hex.EncodeToString(bytes[:])
}
