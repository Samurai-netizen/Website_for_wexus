// Package httpapi — HTTP-слой: маршруты, обработчики, middleware.
package httpapi

import (
	"log/slog"
	"net/http"
	"time"

	"wexus/backend/internal/config"
	"wexus/backend/internal/ratelimit"
	"wexus/backend/internal/service"
	"wexus/backend/internal/storage"
)

type Server struct {
	cfg      config.Config
	log      *slog.Logger
	store    *storage.Store
	requests *service.Requests
	auth     *service.Auth

	formLimiter  *ratelimit.Limiter // POST /api/requests
	loginLimiter *ratelimit.Limiter // POST /api/auth/login
}

type Deps struct {
	Config   config.Config
	Log      *slog.Logger
	Store    *storage.Store
	Requests *service.Requests
	Auth     *service.Auth
}

func New(d Deps) *Server {
	return &Server{
		cfg: d.Config, log: d.Log, store: d.Store, requests: d.Requests, auth: d.Auth,
		formLimiter:  ratelimit.New(5, time.Minute),
		loginLimiter: ratelimit.New(10, 5*time.Minute),
	}
}

// Limiters даёт доступ к ограничителям (для периодической очистки и тестов).
func (s *Server) Limiters() []*ratelimit.Limiter {
	return []*ratelimit.Limiter{s.formLimiter, s.loginLimiter}
}

// Handler собирает маршрутизатор (шаблоны маршрутов net/http Go 1.22+).
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()

	// Публичная часть
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/public/config", s.handlePublicConfig)
	mux.HandleFunc("POST /api/requests", s.rateLimited(s.formLimiter, s.handleCreateRequest))

	// Аутентификация
	mux.HandleFunc("POST /api/auth/login", s.rateLimited(s.loginLimiter, s.handleLogin))
	mux.HandleFunc("POST /api/auth/logout", s.handleLogout)
	mux.HandleFunc("GET /api/auth/me", s.requireAdmin(s.handleMe))

	// Админ-панель
	mux.HandleFunc("GET /api/admin/requests", s.requireAdmin(s.handleListRequests))
	mux.HandleFunc("GET /api/admin/requests.csv", s.requireAdmin(s.handleExportCSV))
	mux.HandleFunc("GET /api/admin/requests/{id}", s.requireAdmin(s.handleGetRequest))
	mux.HandleFunc("PATCH /api/admin/requests/{id}", s.requireAdmin(s.handleUpdateRequest))
	mux.HandleFunc("DELETE /api/admin/requests/{id}", s.requireAdmin(s.handleDeleteRequest))
	mux.HandleFunc("GET /api/admin/stats", s.requireAdmin(s.handleStats))
	mux.HandleFunc("GET /api/admin/settings", s.requireAdmin(s.handleGetSettings))
	mux.HandleFunc("PUT /api/admin/settings", s.requireAdmin(s.handlePutSettings))

	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not_found", "Нет такого метода API")
	})

	return s.withLogging(s.withRecover(withSecurityHeaders(mux)))
}
