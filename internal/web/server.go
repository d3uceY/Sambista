package web

import (
	"bytes"
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"sambista/internal/samba"
	"sambista/internal/update"
	appversion "sambista/internal/version"
)

type Server struct {
	mgr       samba.Manager
	auth      *Auth
	demo      bool
	web       fs.FS
	updates   *update.Manager
	resources *resourceCache
	summary   *resourceCache
}

func NewServer(mgr samba.Manager, auth *Auth, demo bool) http.Handler {
	web, err := fs.Sub(webFiles, "web")
	if err != nil {
		panic(err)
	}
	updates := update.New(appversion.Version)
	updates.AllowInstall = !demo && runtime.GOOS == "linux" && os.Geteuid() == 0
	s := &Server{mgr: mgr, auth: auth, demo: demo, web: web, updates: updates}
	s.resources = newResourceCache(mgr.Resources)
	s.resources.refresh = monitorRefreshInterval
	s.resources.idle = monitorIdleTimeout
	s.summary = newResourceCache(mgr.ResourcesSummary)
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
	mux.HandleFunc("GET /api/groups", s.guard(s.handleGroups))
	mux.HandleFunc("POST /api/users", s.guard(s.handleCreateUser))
	mux.HandleFunc("POST /api/users/{name}/password", s.guard(s.handlePassword))
	mux.HandleFunc("POST /api/users/{name}/disable", s.guard(s.handleEnabled(false)))
	mux.HandleFunc("POST /api/users/{name}/enable", s.guard(s.handleEnabled(true)))
	mux.HandleFunc("DELETE /api/users/{name}", s.guard(s.handleDeleteUser))
	mux.HandleFunc("GET /api/activity", s.guard(s.handleActivity))
	mux.HandleFunc("GET /api/resources", s.guard(s.handleResources))
	mux.HandleFunc("GET /api/disk", s.guard(s.handleDisk))
	mux.HandleFunc("GET /api/fs/disks", s.guard(s.handleMountedDisks))
	mux.HandleFunc("GET /api/fs/list", s.guard(s.handleBrowse))
	mux.HandleFunc("POST /api/fs/mkdir", s.guard(s.handleMakeDirectory))
	mux.HandleFunc("GET /api/backup-jobs/current", s.guard(s.handleBackupStatus))
	mux.HandleFunc("POST /api/shares/{name}/backup", s.guard(s.handleStartBackup))
	mux.HandleFunc("POST /api/backup-jobs/current/cancel", s.guard(s.handleCancelBackup))
	mux.HandleFunc("POST /api/service/reload", s.guard(s.handleReload))
	mux.HandleFunc("POST /api/service/restart", s.guard(s.handleRestart))
	mux.HandleFunc("POST /api/service/enable", s.guard(s.handleBoot(true)))
	mux.HandleFunc("POST /api/service/disable", s.guard(s.handleBoot(false)))
	mux.HandleFunc("POST /api/backups/{name}/restore", s.guard(s.handleRestore))
	mux.HandleFunc("POST /api/config/test", s.guard(s.handleTest))
	mux.HandleFunc("GET /api/update", s.guard(s.handleUpdateCheck))
	mux.HandleFunc("POST /api/update/install", s.guard(s.handleUpdateInstall))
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

func (s *Server) handleGroups(w http.ResponseWriter, r *http.Request) {
	groups, err := s.mgr.Groups(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"groups": groups})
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

func (s *Server) handleResources(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	cache := s.resources
	if r.URL.Query().Get("summary") == "1" {
		cache = s.summary
	}
	cache.touch()
	v, ok := cache.latest()
	if !ok {
		v = samba.ResourceView{Notice: "Resource monitor is starting."}
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleDisk(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, err := s.mgr.DiskUsage(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleMountedDisks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, err := s.mgr.MountedDisks(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleBrowse(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, err := s.mgr.Browse(r.Context(), r.URL.Query().Get("path"))
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleMakeDirectory(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Path string `json:"path"`
		Name string `json:"name"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		fail(w, http.StatusBadRequest, "Invalid request")
		return
	}
	v, err := s.mgr.MakeDirectory(r.Context(), body.Path, body.Name)
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"ok": true, "path": v})
}

func (s *Server) handleBackupStatus(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	v, err := s.mgr.BackupStatus(r.Context())
	if err != nil {
		fail(w, http.StatusInternalServerError, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *Server) handleStartBackup(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Destination string `json:"destination"`
	}
	if err := decodeJSON(w, r, &body); err != nil || strings.TrimSpace(body.Destination) == "" {
		fail(w, http.StatusBadRequest, "Choose a backup folder")
		return
	}
	job, err := s.mgr.StartBackup(r.Context(), r.PathValue("name"), body.Destination)
	if err != nil {
		if errors.Is(err, samba.ErrBackupRunning) {
			fail(w, http.StatusConflict, sanitizeError(err))
			return
		}
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusAccepted, map[string]any{"job": job})
}

func (s *Server) handleCancelBackup(w http.ResponseWriter, r *http.Request) {
	if err := s.mgr.CancelBackup(r.Context()); err != nil {
		fail(w, http.StatusConflict, sanitizeError(err))
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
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

func (s *Server) handleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	st := s.updates.Check(r.Context(), r.URL.Query().Get("refresh") == "1")
	if s.demo {
		st.CanInstall = false
		if st.Available {
			st.Reason = "Updates are disabled in demo mode."
		}
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) handleUpdateInstall(w http.ResponseWriter, r *http.Request) {
	if s.demo {
		fail(w, http.StatusForbidden, "Updates are disabled in demo mode")
		return
	}
	if os.Geteuid() != 0 {
		fail(w, http.StatusForbidden, "Run sambista as root to install updates")
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 3*time.Minute)
	defer cancel()
	res, err := s.updates.Install(ctx)
	if err != nil {
		fail(w, http.StatusBadRequest, sanitizeError(err))
		return
	}
	res.Restarting = update.SystemdManaged()
	writeJSON(w, http.StatusOK, res)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
	if res.Restarting {
		go restartSambista()
	}
}

func restartSambista() {
	time.Sleep(800 * time.Millisecond)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, "systemctl", "--no-block", "restart", "sambista").CombinedOutput()
	if err != nil {
		log.Printf("sambista: restart after update failed: %v %s", err, strings.TrimSpace(string(out)))
	}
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
	cache := "public, max-age=3600"
	if name == "index.html" {
		cache = "no-store"
	} else if name == "app.css" || name == "app.js" {
		cache = "no-cache"
	}
	s.serveFile(w, r, name, cache)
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
	case strings.HasSuffix(name, ".svg"):
		w.Header().Set("Content-Type", "image/svg+xml")
	case strings.HasSuffix(name, ".woff2"):
		w.Header().Set("Content-Type", "font/woff2")
	case strings.HasSuffix(name, ".txt"):
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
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
