package httpapi

import (
	"context"
	"net/http"
	"time"

	"wexus/backend/internal/domain"
	"wexus/backend/internal/service"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	if err := s.store.Ping(ctx); err != nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"status": "db_unavailable"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// GET /api/public/config — параметры калькулятора, накопители, характеристики, сценарии (FR-05).
func (s *Server) handlePublicConfig(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.PublicConfig(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, cfg)
}

// POST /api/requests — заявка на тестирование прототипа (FR-01, FR-02, FR-03).
func (s *Server) handleCreateRequest(w http.ResponseWriter, r *http.Request) {
	var in domain.CreateRequestInput
	if !decodeJSON(w, r, &in, 16<<10) {
		return
	}
	outcome, id, fields, err := s.requests.Create(r.Context(), in, service.Meta{
		IP: s.clientIP(r), UserAgent: r.UserAgent(),
	})
	switch {
	case err != nil:
		s.internal(w, r, err)
	case len(fields) > 0:
		writeValidation(w, fields)
	case outcome == service.Duplicate:
		writeJSON(w, http.StatusOK, map[string]any{
			"status":  "duplicate",
			"message": "Заявка с этим e-mail уже есть, мы её видим. Повторно отправлять не нужно.",
		})
	default:
		// Для ловушки ответ такой же, как для настоящей заявки, чтобы бот не понял, что его отсеяли.
		resp := map[string]any{"status": "created", "message": "Заявка принята. Ответим на указанный e-mail."}
		if outcome == service.Created {
			resp["id"] = id
		}
		writeJSON(w, http.StatusCreated, resp)
	}
}
