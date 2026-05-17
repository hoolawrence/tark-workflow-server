package tasks

import (
	"context"
	"embed"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/001_create_tasks.sql
var migrationFS embed.FS

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{db: db}
}

func (s *PostgresStore) EnsureSchema(ctx context.Context) error {
	sql, err := migrationFS.ReadFile("migrations/001_create_tasks.sql")
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, string(sql))
	return err
}

func (s *PostgresStore) CreateTask(ctx context.Context, task Task) (Task, error) {
	_, err := s.db.Exec(ctx, `
		INSERT INTO workflow_tasks (
			task_id, title, description, requester, source_chat_id, source_message_id,
			priority, status, assigned_role, github_issue_url, github_pr_url, demo_url,
			created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`, task.TaskID, task.Title, task.Description, task.Requester, task.SourceChatID, task.SourceMessageID,
		task.Priority, task.Status, task.AssignedRole, task.GitHubIssueURL, task.GitHubPRURL, task.DemoURL,
		task.CreatedAt, task.UpdatedAt)
	if err != nil {
		return Task{}, err
	}
	return task, nil
}

func (s *PostgresStore) GetTask(ctx context.Context, taskID string) (Task, error) {
	row := s.db.QueryRow(ctx, `
		SELECT task_id, title, description, requester, source_chat_id, source_message_id,
			priority, status, assigned_role, github_issue_url, github_pr_url, demo_url,
			created_at, updated_at
		FROM workflow_tasks
		WHERE task_id = $1
	`, taskID)
	return scanTask(row)
}

func (s *PostgresStore) UpdateTask(ctx context.Context, task Task) (Task, error) {
	row := s.db.QueryRow(ctx, `
		UPDATE workflow_tasks
		SET title = $2,
			description = $3,
			requester = $4,
			source_chat_id = $5,
			source_message_id = $6,
			priority = $7,
			status = $8,
			assigned_role = $9,
			github_issue_url = $10,
			github_pr_url = $11,
			demo_url = $12,
			updated_at = $13
		WHERE task_id = $1
		RETURNING task_id, title, description, requester, source_chat_id, source_message_id,
			priority, status, assigned_role, github_issue_url, github_pr_url, demo_url,
			created_at, updated_at
	`, task.TaskID, task.Title, task.Description, task.Requester, task.SourceChatID, task.SourceMessageID,
		task.Priority, task.Status, task.AssignedRole, task.GitHubIssueURL, task.GitHubPRURL, task.DemoURL,
		task.UpdatedAt)
	return scanTask(row)
}

func (s *PostgresStore) ListTasks(ctx context.Context, limit int) ([]Task, error) {
	rows, err := s.db.Query(ctx, `
		SELECT task_id, title, description, requester, source_chat_id, source_message_id,
			priority, status, assigned_role, github_issue_url, github_pr_url, demo_url,
			created_at, updated_at
		FROM workflow_tasks
		ORDER BY created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tasks := make([]Task, 0)
	for rows.Next() {
		task, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	return tasks, rows.Err()
}

type taskScanner interface {
	Scan(dest ...any) error
}

func scanTask(scanner taskScanner) (Task, error) {
	var task Task
	err := scanner.Scan(
		&task.TaskID,
		&task.Title,
		&task.Description,
		&task.Requester,
		&task.SourceChatID,
		&task.SourceMessageID,
		&task.Priority,
		&task.Status,
		&task.AssignedRole,
		&task.GitHubIssueURL,
		&task.GitHubPRURL,
		&task.DemoURL,
		&task.CreatedAt,
		&task.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Task{}, ErrNotFound
	}
	return task, err
}
