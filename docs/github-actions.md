# GitHub Actions

## CI

Workflow: `.github/workflows/ci.yml`

Runs on push and pull request:

- `go mod download`
- `go test ./...`
- `go build ./cmd/server`
- `docker build`

## Production Image

Workflow: `.github/workflows/production-image.yml`

Runs manually from GitHub Actions and uses the `production` Environment.

Output:

- `ghcr.io/hoolawrence/tark-workflow-server:production`
- `ghcr.io/hoolawrence/tark-workflow-server:sha-<commit>`

This workflow only publishes the server image. It does not deploy to a VM or cloud runtime yet.

## Required Next Deployment Secrets

For actual production deployment, add one deployment target and its secrets. The recommended simplest path is:

- Managed PostgreSQL
- One container service running the GHCR image
- Environment variables:
  - `DATABASE_URL`
  - `GITHUB_DRY_RUN`
  - `GITHUB_OWNER`
  - `GITHUB_REPO`
  - `GITHUB_TOKEN` or GitHub App credentials

`TELEGRAM_API_ID` and `TELEGRAM_API_HASH` belong to the Android APK build, not this Go server.
