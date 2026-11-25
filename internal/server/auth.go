package server

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/vukyn/card-fight/internal/auth"
)

// sessionCookie holds the raw session token. It is HttpOnly and SameSite=Strict,
// never Secure: the server listens on plain-HTTP loopback only.
const sessionCookie = "cf_session"

const (
	msgNotLoggedIn     = "Chưa đăng nhập"
	msgBadCredentials  = "Sai tên đăng nhập hoặc mật khẩu"
	msgTaken           = "Tên đăng nhập đã có người dùng"
	msgInvalidUsername = "Tên đăng nhập 3–20 ký tự: chữ thường, số, _"
	msgInvalidPassword = "Mật khẩu 8–72 ký tự"
	msgInternal        = "lỗi máy chủ"
)

type userKey struct{}

// userFrom returns the logged-in user the session gate stored in ctx.
func userFrom(ctx context.Context) (auth.User, bool) {
	u, ok := ctx.Value(userKey{}).(auth.User)
	return u, ok
}

// gated reports whether a path needs a session: every /api/ route except
// /api/auth/, and /ws/. The path is cleaned first so dot segments cannot slip
// a gated route under the public /api/auth/ prefix.
func gated(p string) bool {
	p = path.Clean("/"+p) + "/"
	if strings.HasPrefix(p, "/ws/") {
		return true
	}
	return strings.HasPrefix(p, "/api/") && !strings.HasPrefix(p, "/api/auth/")
}

// requireSession answers 401 for a gated path without a valid cf_session and
// stores the user in the request context otherwise. It runs before the mux, so a
// WebSocket without a session is refused before the upgrade. A nil Config.Auth
// (tests only) disables it.
func (s *Server) requireSession(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Auth == nil || !gated(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		user, err := s.sessionUser(r)
		if errors.Is(err, auth.ErrNoSession) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msgNotLoggedIn})
			return
		}
		if err != nil {
			log.Printf("session: %v", err)
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": msgInternal})
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// sessionUser resolves the request's cookie; a missing cookie is auth.ErrNoSession.
func (s *Server) sessionUser(r *http.Request) (auth.User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return auth.User{}, auth.ErrNoSession
	}
	return s.cfg.Auth.UserBySession(r.Context(), c.Value)
}

func setSessionCookie(w http.ResponseWriter, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		MaxAge:   int(auth.SessionTTL.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

// requireJSON is the CSRF guard every state-changing POST keeps: only
// application/json passes, so a cross-site HTML form cannot reach the handler.
func requireJSON(w http.ResponseWriter, r *http.Request) bool {
	if mt, _, err := mime.ParseMediaType(r.Header.Get("Content-Type")); err != nil || mt != "application/json" {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "content-type must be application/json"})
		return false
	}
	return true
}

// readCredentials decodes {username, password} under the maxCreateBody cap.
func readCredentials(w http.ResponseWriter, r *http.Request) (username, password string, ok bool) {
	if !requireJSON(w, r) {
		return "", "", false
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxCreateBody)
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			writeJSON(w, http.StatusRequestEntityTooLarge, map[string]string{"error": "body too large"})
			return "", "", false
		}
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bad json"})
		return "", "", false
	}
	return req.Username, req.Password, true
}

// writeAuthError maps auth errors to responses; anything unexpected is a generic 500.
func writeAuthError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, auth.ErrInvalidUsername):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": msgInvalidUsername})
	case errors.Is(err, auth.ErrInvalidPassword):
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": msgInvalidPassword})
	case errors.Is(err, auth.ErrTaken):
		writeJSON(w, http.StatusConflict, map[string]string{"error": msgTaken})
	case errors.Is(err, auth.ErrBadCredentials):
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msgBadCredentials})
	default:
		log.Printf("auth: %v", err)
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": msgInternal})
	}
}

func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	username, password, ok := readCredentials(w, r)
	if !ok {
		return
	}
	user, token, err := s.cfg.Auth.Register(r.Context(), username, password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	setSessionCookie(w, token)
	writeJSON(w, http.StatusCreated, map[string]string{"username": user.Username})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	username, password, ok := readCredentials(w, r)
	if !ok {
		return
	}
	user, token, err := s.cfg.Auth.Login(r.Context(), username, password)
	if err != nil {
		writeAuthError(w, err)
		return
	}
	setSessionCookie(w, token)
	writeJSON(w, http.StatusOK, map[string]string{"username": user.Username})
}

// handleLogout deletes the session (if any) and always clears the cookie.
func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if !requireJSON(w, r) {
		return
	}
	clearSessionCookie(w)
	if c, err := r.Cookie(sessionCookie); err == nil {
		if err := s.cfg.Auth.Logout(r.Context(), c.Value); err != nil {
			writeAuthError(w, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	user, err := s.sessionUser(r)
	if errors.Is(err, auth.ErrNoSession) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": msgNotLoggedIn})
		return
	}
	if err != nil {
		writeAuthError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"username": user.Username})
}
