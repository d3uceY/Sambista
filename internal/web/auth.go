package web

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const (
	cookieName   = "sambista_session"
	sessionLife  = 12 * time.Hour
	pbkdf2Rounds = 210000
)

type authFile struct {
	Salt       string    "json:\"salt\""
	Hash       string    "json:\"hash\""
	Iterations int       "json:\"iterations\""
	Created    time.Time "json:\"created\""
}

type attempt struct {
	count int
	until time.Time
}

type Auth struct {
	mu       sync.Mutex
	path     string
	salt     []byte
	hash     []byte
	iter     int
	demo     bool
	sessions map[string]time.Time
	attempts map[string]*attempt
}

// NewAuth loads the admin password, creating one on first run.
func NewAuth(path string, demo bool) (*Auth, string, error) {
	a := &Auth{
		path:     path,
		iter:     pbkdf2Rounds,
		demo:     demo,
		sessions: map[string]time.Time{},
		attempts: map[string]*attempt{},
	}
	if demo {
		a.salt = []byte("sambista-demo-salt")
		h, err := pbkdf2.Key(sha256.New, "demo", a.salt, 10000, 32)
		if err != nil {
			return nil, "", err
		}
		a.hash = h
		return a, "", nil
	}
	if b, err := os.ReadFile(path); err == nil {
		var f authFile
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, "", fmt.Errorf("read %s: %w", path, err)
		}
		salt, err := base64.StdEncoding.DecodeString(f.Salt)
		if err != nil {
			return nil, "", err
		}
		hash, err := base64.StdEncoding.DecodeString(f.Hash)
		if err != nil {
			return nil, "", err
		}
		if f.Iterations > 0 {
			a.iter = f.Iterations
		}
		a.salt, a.hash = salt, hash
		return a, "", nil
	} else if !os.IsNotExist(err) {
		return nil, "", err
	}

	password := generatePassword()
	if err := a.savePassword(password); err != nil {
		return nil, "", err
	}
	return a, password, nil
}

func (a *Auth) savePassword(password string) error {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	hash, err := pbkdf2.Key(sha256.New, password, salt, a.iter, 32)
	if err != nil {
		return err
	}
	a.salt, a.hash = salt, hash
	f := authFile{
		Salt:       base64.StdEncoding.EncodeToString(salt),
		Hash:       base64.StdEncoding.EncodeToString(hash),
		Iterations: a.iter,
		Created:    time.Now(),
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(a.path), 0700); err != nil {
		return err
	}
	return os.WriteFile(a.path, append(b, '\n'), 0600)
}

func generatePassword() string {
	const alphabet = "abcdefghjkmnpqrstuvwxyz23456789"
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	for i := range buf {
		buf[i] = alphabet[int(buf[i])%len(alphabet)]
	}
	return string(buf[0:4]) + "-" + string(buf[4:8]) + "-" + string(buf[8:12])
}

func (a *Auth) verify(password string) bool {
	if a.demo {
		return password == "demo"
	}
	hash, err := pbkdf2.Key(sha256.New, password, a.salt, a.iter, 32)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(hash, a.hash) == 1
}

func (a *Auth) allowed(ip string) bool {
	a.mu.Lock()
	defer a.mu.Unlock()
	at := a.attempts[ip]
	if at == nil {
		return true
	}
	if time.Now().After(at.until) {
		delete(a.attempts, ip)
		return true
	}
	return at.count < 5
}

func (a *Auth) fail(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	at := a.attempts[ip]
	if at == nil || time.Now().After(at.until) {
		a.attempts[ip] = &attempt{count: 1, until: time.Now().Add(5 * time.Minute)}
		return
	}
	at.count++
}

func (a *Auth) clear(ip string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.attempts, ip)
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

func (a *Auth) newSession() string {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		panic(err)
	}
	token := base64.RawURLEncoding.EncodeToString(buf)
	a.mu.Lock()
	a.sessions[token] = time.Now().Add(sessionLife)
	a.mu.Unlock()
	return token
}

func (a *Auth) session(token string) bool {
	if token == "" {
		return false
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	exp, ok := a.sessions[token]
	if !ok {
		return false
	}
	if time.Now().After(exp) {
		delete(a.sessions, token)
		return false
	}
	return true
}

func (a *Auth) drop(token string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.sessions, token)
}

func (a *Auth) authenticated(r *http.Request) bool {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return false
	}
	return a.session(c.Value)
}

func (a *Auth) setCookie(w http.ResponseWriter, r *http.Request, token string) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    token,
		Path:     "/",
		MaxAge:   int(sessionLife.Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
		Secure:   r.TLS != nil,
	})
}

func (a *Auth) clearCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     cookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func ResetPassword(path string) (string, error) {
	a := &Auth{path: path, iter: pbkdf2Rounds}
	password := generatePassword()
	if err := a.savePassword(password); err != nil {
		return "", err
	}
	return password, nil
}

func sanitizeError(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) > 220 {
		s = s[:220] + "..."
	}
	return s
}
