package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"sambista/internal/samba"
	appversion "sambista/internal/version"
)

type Server struct {
	mgr  samba.Manager
	auth *Auth
	demo bool
	web  fs.FS
}

func NewServer(mgr samba.Manager, auth *Auth, demo bool) http.Handler {
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	s := &Server{mgr: mgr, auth: auth, demo: demo, web: web}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/session", s.handleSession)
	mux.HandleFunc("POST /api/login", s.handleLogin)
	mux.HandleFunc("POST /api/logout", s.handleLogout)
	mux.HandleFunc("GET /api/health", s.handleHealth)
	mux.HandleFunc("GET /api/overview", s.guard(s.handleOverview))
	mux.HandleFunc("GET /api/shares", s.guard(s.handleShares))
	mux.HandleFunc("POST /api/shares", s.guard(s.handleCreateShare))
	mux.HandleFunc("PUT /api/shares/{name}", s.guard(s.handleUpdateShare))
	mux.HandleFunc("DELETE /api/shares/{name}", s.guard(s.handleDeleteShare))
	mux.HandleFunc("GET /api/users", s.guard(s.handleUsers))
	mux.HandleFunc("POST /api/users", s.guard(s.handleCreateUser))
	mux.HandleFunc("POST /api/users/{name}/password", s.guard(s.handlePassword))
	mux.HandleFunc("POST /api/users/{name}/disable", s.guard(s.handleEnabled(false)))
	mux.HandleFunc("POST /api/users/{name}/enable", s.guard(s.handleEnabled(true)))
	mux.HandleFunc("DELETE /api/users/{name}", s.guard(s.handleDeleteUser))
	mux.HandleFunc("GET /api/activity", s.guard(s.handleActivity))
	mux.HandleFunc("POST /api/service/reload", s.guard(s.handleReload))
	mux.HandleFunc("POST /api/service/restart", s.guard(s.handleRestart))
	mux.HandleFunc("POST /api/service/enable", s.guard(s.handleBoot(true)))
	mux.HandleFunc("POST /api/service/disable", s.guard(s.handleBoot(false)))
	mux.HandleFunc("POST /api/backups/{name}/restore", s.guard(s.handleRestore))
	mux.HandleFunc("POST /api/config/test", s.guard(s.handleTest))
	mux.HandleFunc("GET /", s.handleStatic)
	return securityHeaders(mux)
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data:; style-src 'self'; script-src 'self'; connect-src 'self'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "no-referrer")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.auth.authenticated(r) {
			fail(w, http.StatusUnauthorized, "Sign in required")
			return
		}
		if r.Method != http.MethodGet && !sameOriginJSON(r) {
			fail(w, http.StatusForbidden, "Invalid request")
			return
		}
		next(w, r)
	}
}

func sameOriginJSON(r *http.Request) bool {
	if !strings.HasPrefix(strings.ToLower(r.Header.Get("Content-Type")), "application/json") {
		return false
	}
	if origin := r.Header.Get("Origin"); origin != "" {
		host := strings.TrimPrefix(strings.TrimPrefix(origin, "http://"), "https://")
		if host != r.Host {
			return false
		}
	}
	return true
}

func (s *Server) handleSession(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"authenticated": s.auth.authenticated(r),
		"demo":          s.demo,
		"version":       appversion.Version,
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	if !sameOriginJSON(r) {
		fail(w, http.StatusForbidden, "Invalid request")
		return
	}
	ip := clientIP(r)
	if !s.auth.allowed(ip) {
		fail(w, http.StatusTooManyRequests, "Too many attempts. Wait 5 minutes.")
		return
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if !s.auth.verify(body.Password) {
		s.auth.fail(ip)
		fail(w, http.StatusUnauthorized, "Wrong password")
		return
	}
	s.auth.clear(ip)
	s.auth.setCookie(w, r, s.auth.newSession())
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(cookieName); err == nil {
		s.auth.drop(c.Value)
	}
	s.auth.clearCookie(w)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleOverview(w http.ResponseWriter, r *http.Request) {
	v, err := s.mgr.Overview(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleShares(w http.ResponseWriter, r *http.Request) {
	v, err := s.mgr.Shares(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"shares": v})
}

func (s *Server) handleCreateShare(w http.ResponseWriter, r *http.Request) {
	var in samba.ShareInput
	if err := decodeJSON(w, r, &in); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	warnings, err := s.mgr.CreateShare(r.Context(), in)
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warnings": warnings})
}

func (s *Server) handleUpdateShare(w http.ResponseWriter, r *http.Request) {
	var in samba.ShareInput
	if err := decodeJSON(w, r, &in); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	warnings, err := s.mgr.UpdateShare(r.Context(), r.PathValue("name"), in)
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warnings": warnings})
}

func (s *Server) handleDeleteShare(w http.ResponseWriter, r *http.Request) {
	warnings, err := s.mgr.DeleteShare(r.Context(), r.PathValue("name"))
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warnings": warnings})
}

func (s *Server) handleUsers(w http.ResponseWriter, r *http.Request) {
	v, err := s.mgr.Users(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name       string `json:"name"`
		Password   string `json:"password"`
		CreateUnix bool   `json:"create_unix"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if err := s.mgr.CreateUser(r.Context(), body.Name, body.Password, body.CreateUnix); err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handlePassword(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	if err := s.mgr.SetPassword(r.Context(), r.PathValue("name"), body.Password); err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleEnabled(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.mgr.SetUserEnabled(r.Context(), r.PathValue("name"), enabled); err != nil {
			fail(w, http.StatusBadRequest, sanitizeError(err))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.DeleteUser(r.Context(), r.PathValue("name")); err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleActivity(w http.ResponseWriter, r *http.Request) {
	v, err := s.mgr.Activity(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleReload(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Reload(r.Context()); err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleRestart(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.Restart(r.Context()); err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleBoot(enabled bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := s.mgr.SetBoot(r.Context(), enabled); err != nil {
			fail(w, http.StatusBadRequest, sanitizeError(err))
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	}
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	warnings, err := s.mgr.RestoreBackup(r.Context(), r.PathValue("name"))
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "warnings": warnings})
}

func (s *Server) handleTest(w http.ResponseWriter, r *http.Request) {
	v, err := s.mgr.TestConfig(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleStatic(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		fail(w, http.StatusNotFound, "Not found")
		return
	}
	if r.URL.Path == "/" {
		s.serveFile(w, r, "index.html", "no-store")
		return
	}
	name := strings.TrimPrefix(r.URL.Path, "/")
	if strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	if _, err := fs.Stat(s.web, name); err != nil {
		http.NotFound(w, r)
		return
	}
	s.serveFile(w, r, name, "public, max-age=3600")
}

func (s *Server) serveFile(w http.ResponseWriter, r *http.Request, name, cache string) {
	b, err := fs.ReadFile(s.web, name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Cache-Control", cache)
	switch {
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	case strings.HasSuffix(name, ".png"):
		w.Header().Set("Content-Type", "image/png")
	default:
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
	}
	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(b))
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

func decodeJSON(w http.ResponseWriter, r *http.Request, v any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	return nil
}

//go:embed web
var webFiles embed.FS
