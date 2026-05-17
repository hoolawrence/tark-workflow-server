package httpapi

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/hoolawrence/tark-workflow-server/internal/config"
	"github.com/hoolawrence/tark-workflow-server/internal/tasks"
)

type Server struct {
	service *tasks.Service
	cfg     config.Config
	logger  *slog.Logger
}

func NewServer(service *tasks.Service, cfg config.Config, logger *slog.Logger) *Server {
	return &Server{
		service: service,
		cfg:     cfg,
		logger:  logger,
	}
}

func (s *Server) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /api/tasks/draft", s.createDraft)
	mux.HandleFunc("GET /api/tasks", s.listTasks)
	mux.HandleFunc("/api/tasks/", s.taskAction)
	return s.withCORS(s.withRequestLog(mux))
}

func (s *Server) healthz(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) createDraft(w http.ResponseWriter, r *http.Request) {
	var req tasks.DraftTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err)
		return
	}
	task, err := s.service.CreateDraft(r.Context(), req)
	if err != nil {
		writeError(w, http.StatusBadRequest, "create_task_failed", err)
		return
	}
	writeJSON(w, http.StatusCreated, task)
}

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := s.service.ListTasks(r.Context(), limit)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "list_tasks_failed", err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"tasks": items})
}

func (s *Server) taskAction(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/api/tasks/")
	parts := strings.Split(strings.Trim(rest, "/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		writeError(w, http.StatusNotFound, "not_found", nil)
		return
	}

	taskID := parts[0]
	if r.Method == http.MethodGet && len(parts) == 1 {
		task, err := s.service.GetTask(r.Context(), taskID)
		s.writeTaskResult(w, task, err)
		return
	}
	if r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "approve" {
		task, err := s.service.Approve(r.Context(), taskID)
		s.writeTaskResult(w, task, err)
		return
	}
	if r.Method == http.MethodPost && len(parts) == 2 && parts[1] == "reject" {
		task, err := s.service.Reject(r.Context(), taskID)
		s.writeTaskResult(w, task, err)
		return
	}
	writeError(w, http.StatusNotFound, "not_found", nil)
}

func (s *Server) writeTaskResult(w http.ResponseWriter, task tasks.Task, err error) {
	if err == nil {
		writeJSON(w, http.StatusOK, task)
		return
	}
	if errors.Is(err, tasks.ErrNotFound) {
		writeError(w, http.StatusNotFound, "task_not_found", err)
		return
	}
	writeError(w, http.StatusBadRequest, "task_request_failed", err)
}

func (s *Server) withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", s.cfg.AllowedOrigin)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) withRequestLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.logger.Info("http request", "method", r.Method, "path", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func writeError(w http.ResponseWriter, status int, code string, err error) {
	message := code
	if err != nil {
		message = err.Error()
	}
	writeJSON(w, status, map[string]string{
		"error":   code,
		"message": message,
	})
}
