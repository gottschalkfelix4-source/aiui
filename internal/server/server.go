package server

import (
	"crypto/rand"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/aiui/aiui/internal/config"
	"github.com/aiui/aiui/internal/store"
)

//go:embed all:webdist
var webFS embed.FS

const sessionCookie = "aiui_session"

type Server struct {
	cfg       config.Config
	st        *store.Store
	session   string // gültiges Session-Token (in-memory)
	providers map[string]providerEntry
}

type providerEntry struct {
	info config.Provider
}

func New(cfg config.Config, st *store.Store) *Server {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	s := &Server{
		cfg:       cfg,
		st:        st,
		session:   hex.EncodeToString(b),
		providers: make(map[string]providerEntry, len(cfg.Providers)),
	}
	for _, p := range cfg.Providers {
		s.providers[p.ID] = providerEntry{info: p}
	}
	return s
}

func (s *Server) Routes() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)

	r.Get("/api/health", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	r.Get("/api/config", s.handleConfig)
	r.Post("/api/login", s.handleLogin)
	r.Post("/api/logout", s.handleLogout)

	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/api/providers", s.handleProviders)
		r.Get("/api/chats", s.handleListChats)
		r.Post("/api/chats", s.handleCreateChat)
		r.Get("/api/chats/{id}", s.handleGetChat)
		r.Patch("/api/chats/{id}", s.handleUpdateChat)
		r.Delete("/api/chats/{id}", s.handleDeleteChat)
		r.Post("/api/chats/{id}/completions", s.handleCompletions)
		r.Get("/api/chats/{id}/messages/{mid}/variants", s.handleVariants)
		r.Post("/api/chats/{id}/messages/{mid}/activate", s.handleActivateVariant)
	})

	// Statisches Frontend (SPA-Fallback auf index.html)
	web, err := fs.Sub(webFS, "webdist")
	if err != nil {
		log.Fatalf("webdist: %v", err)
	}
	fileServer := http.FileServer(http.FS(web))
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		p := strings.TrimPrefix(req.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(web, p); err != nil {
			// Pfad ist keine Datei -> SPA-Fallback auf index.html
			if _, err := fs.Stat(web, "index.html"); err != nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				_, _ = w.Write([]byte("<!doctype html><meta charset=\"utf-8\"><title>aiui</title>" +
					"<p style=\"font-family:sans-serif;padding:2rem\">Frontend ist nicht gebaut. " +
					"<code>cd web &amp;&amp; npm install &amp;&amp; npm run build</code> ausführen " +
					"und aiui neu starten.</p>"))
				return
			}
			req.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, req)
	})
	return r
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.Password == "" {
			next.ServeHTTP(w, r)
			return
		}
		cookie, err := r.Cookie(sessionCookie)
		if err == nil && subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.session)) == 1 {
			next.ServeHTTP(w, r)
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nicht authentifiziert"})
	})
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"authRequired": s.cfg.Password != "",
		"authed":       s.cfg.Password == "" || s.hasValidSessionCookie(r),
	})
}

func (s *Server) hasValidSessionCookie(r *http.Request) bool {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(cookie.Value), []byte(s.session)) == 1
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	if subtle.ConstantTimeCompare([]byte(req.Password), []byte(s.cfg.Password)) != 1 {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "falsches Passwort"})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    s.session,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(30 * 24 * time.Hour),
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleLogout(w http.ResponseWriter, _ *http.Request) {
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
