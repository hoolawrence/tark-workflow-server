package tasks

import "time"

type Priority string

const (
	PriorityLow    Priority = "low"
	PriorityMedium Priority = "medium"
	PriorityHigh   Priority = "high"
	PriorityUrgent Priority = "urgent"
)

type Status string

const (
	StatusDraft              Status = "draft"
	StatusPendingOpsReview   Status = "pending_ops_review"
	StatusRejected           Status = "rejected"
	StatusApproved           Status = "approved"
	StatusGitHubIssueCreated Status = "github_issue_created"
	StatusInDevelopment      Status = "in_development"
	StatusPRCreated          Status = "pr_created"
	StatusMerged             Status = "merged"
	StatusReleased           Status = "released"
)

type AssignedRole string

const (
	RoleOps       AssignedRole = "ops"
	RoleOpsLead   AssignedRole = "ops_lead"
	RoleDeveloper AssignedRole = "developer"
	RoleDevLead   AssignedRole = "dev_lead"
)

type Task struct {
	TaskID          string       `json:"task_id"`
	Title           string       `json:"title"`
	Description     string       `json:"description"`
	Requester       string       `json:"requester"`
	SourceChatID    string       `json:"source_chat_id"`
	SourceMessageID string       `json:"source_message_id"`
	Priority        Priority     `json:"priority"`
	Status          Status       `json:"status"`
	AssignedRole    AssignedRole `json:"assigned_role"`
	GitHubIssueURL  string       `json:"github_issue_url"`
	GitHubPRURL     string       `json:"github_pr_url"`
	DemoURL         string       `json:"demo_url"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

type DraftTaskRequest struct {
	Title           string   `json:"title"`
	Description     string   `json:"description"`
	Requester       string   `json:"requester"`
	SourceChatID    string   `json:"source_chat_id"`
	SourceMessageID string   `json:"source_message_id"`
	MessageText     string   `json:"message_text"`
	Priority        Priority `json:"priority"`
}
