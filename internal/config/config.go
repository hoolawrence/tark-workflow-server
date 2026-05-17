package config

import (
	"os"
	"strings"
)

type Config struct {
	HTTPAddr      string
	DatabaseURL   string
	AllowedOrigin string
	GitHub        GitHubConfig
}

type GitHubConfig struct {
	Token   string
	Owner   string
	Repo    string
	APIBase string
	DryRun  bool
}

func Load() Config {
	return Config{
		HTTPAddr:      env("HTTP_ADDR", ":8080"),
		DatabaseURL:   env("DATABASE_URL", "postgres://tark:tark@localhost:5432/tark_workflow?sslmode=disable"),
		AllowedOrigin: env("CORS_ALLOWED_ORIGIN", "*"),
		GitHub: GitHubConfig{
			Token:   os.Getenv("GITHUB_TOKEN"),
			Owner:   env("GITHUB_OWNER", "hoolawrence"),
			Repo:    env("GITHUB_REPO", "repo_telegram"),
			APIBase: env("GITHUB_API_BASE", "https://api.github.com"),
			DryRun:  envBool("GITHUB_DRY_RUN", true),
		},
	}
}

func env(key string, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func envBool(key string, fallback bool) bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if value == "" {
		return fallback
	}
	return value == "1" || value == "true" || value == "yes" || value == "on"
}
