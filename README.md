# Tark Workflow Server

Go backend for the Tark Telegram Android fork.

## Stack Decision

- Language: Go
- HTTP API: Go standard library
- Database: PostgreSQL
- Optional cache / async coordination: Redis
- Workflow engine roadmap: Temporal with the Go SDK
- Deployment: Docker Compose for local and demo environments, then one container plus managed PostgreSQL in production

PostgreSQL is the default database because the workflow cards are structured, relational, auditable records. Redis is reserved for short-lived locks, rate limits, and async callback coordination. Temporal should be introduced when the product moves from the phase-one client demo to durable GitHub PR, deployment, review, and release workflows.

## Current API

```text
GET  /healthz
GET  /api/tasks?limit=50
GET  /api/tasks/{task_id}
POST /api/tasks/draft
POST /api/tasks/{task_id}/approve
POST /api/tasks/{task_id}/reject
```

`POST /api/tasks/draft` accepts the same source fields used by the Android client:

```json
{
  "requester": "alice",
  "source_chat_id": "chat-123",
  "source_message_id": "42",
  "message_text": "Please add an ops approval step before GitHub issue creation",
  "priority": "medium"
}
```

`POST /api/tasks/{task_id}/approve` creates a GitHub Issue when `GITHUB_DRY_RUN=false` and `GITHUB_TOKEN`, `GITHUB_OWNER`, and `GITHUB_REPO` are configured. In dry-run mode it returns a deterministic display URL so the Android demo can complete the whole flow without requiring a production GitHub App.

## Local Development

Install Go, then:

```bash
go mod download
go test ./...
go run ./cmd/server
```

With Docker:

```bash
cp .env.example .env
docker compose up --build
```

Example request:

```bash
curl -s http://localhost:8080/api/tasks/draft \
  -H 'Content-Type: application/json' \
  -d '{
    "requester":"alice",
    "source_chat_id":"chat-123",
    "source_message_id":"42",
    "message_text":"Please create a requirement card from this Telegram message",
    "priority":"medium"
  }'
```

## Deployment Plan

Phase 1:

- Deploy one API container.
- Use managed PostgreSQL.
- Keep `GITHUB_DRY_RUN=true` for demo environments.
- Connect the Android client to `https://<api-host>/api/tasks/draft`.
- Use GitHub Actions to run CI and publish a production Docker image to GHCR.

Phase 2:

- Add GitHub App authentication instead of a personal token.
- Add Temporal workers for issue-to-PR, demo deploy, ops acceptance, merge, and release flows.
- Add Redis for rate limiting and short-lived workflow callback state.

Phase 3:

- Add Kubernetes or Helm if the organization needs multi-environment rollout.
- Add observability with OpenTelemetry traces, structured logs, and metrics.
