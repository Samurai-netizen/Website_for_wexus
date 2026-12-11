package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"wexus/backend/internal/service"
)

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// POST /api/auth/login (FR-06).
func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in loginInput
	if !decodeJSON(w, r, &in, 4<<10) {
		return
	}
	in.Email = strings.TrimSpace(in.Email)
	if in.Email == "" || in.Password == "" || len(in.Password) > 200 {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Неверный e-mail или пароль")
		return
	}
	res, err := s.auth.Login(r.Context(), in.Email, in.Password)
	if errors.Is(err, service.ErrInvalidCredentials) {
		writeError(w, http.StatusUnauthorized, "invalid_credentials", "Неверный e-mail или пароль")
		return
	}
	if err != nil {
		s.internal(w, r, err)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    res.Token,
		Path:     "/api",
		Expires:  res.ExpiresAt,
		HttpOnly: true, // недоступна из JavaScript — защита от кражи через XSS
		Secure:   s.cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode, // не отправляется с чужих сайтов — защита от CSRF
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"email": res.Email, "csrfToken": res.CSRFToken, "expiresAt": res.ExpiresAt,
	})
}

// POST /api/auth/logout — удаляет сессию в БД и cookie.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.auth.Logout(r.Context(), c.Value); err != nil {
			s.internal(w, r, err)
			return
		}
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/api", Expires: time.Unix(0, 0), MaxAge: -1,
		HttpOnly: true, Secure: s.cfg.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/auth/me — текущий администратор и CSRF-токен (после перезагрузки страницы).
func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	sess := sessionFrom(r)
	writeJSON(w, http.StatusOK, map[string]any{
		"email": sess.Email, "csrfToken": sess.CSRFToken, "expiresAt": sess.ExpiresAt,
	})
}
