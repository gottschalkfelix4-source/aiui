package server

import (
	"embed"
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
const sessionTTL = 30 * 24 * time.Hour

type Server struct {
	cfg config.Config
	st  *store.Store
}

func New(cfg config.Config, st *store.Store) *Server {
	s := &Server{cfg: cfg, st: st}
	s.bootstrap()
	return s
}

// bootstrap legt beim allerersten Start die Provider aus der Env-Konfiguration
// an und macht AIUI_PASSWORD zum Passwort des ersten Admin-Kontos ("admin").
// Ab dem ersten Start werden Provider und User im Admin-Panel verwaltet.
func (s *Server) bootstrap() {
	if n, err := s.st.CountProviders(); err == nil && n == 0 {
		for _, p := range s.cfg.Providers {
			if _, err := s.st.CreateProvider(p.ID, p.Name, p.BaseURL, p.APIKey); err != nil {
				log.Printf("warn: Provider %q konnte nicht angelegt werden: %v", p.ID, err)
			}
		}
	}
	if n, err := s.st.CountUsers(); err == nil && n == 0 && s.cfg.Password != "" {
		if _, err := s.st.CreateUser("admin", "", s.cfg.Password, "admin"); err != nil {
			log.Printf("warn: Admin-Konto konnte nicht angelegt werden: %v", err)
		}
	}
}

// open meldet, ob die Instanz ohne Kontos läuft (dann ohne Auth).
func (s *Server) open() bool {
	n, err := s.st.CountUsers()
	return err != nil || n == 0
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
	r.Post("/api/register", s.handleRegister)

	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Get("/api/providers", s.handleProviders)
		r.Get("/api/chats", s.handleListChats)
		r.Get("/api/chats/search", s.handleSearchChats)
		r.Post("/api/chats", s.handleCreateChat)
		r.Get("/api/chats/{id}", s.handleGetChat)
		r.Patch("/api/chats/{id}", s.handleUpdateChat)
		r.Delete("/api/chats/{id}", s.handleDeleteChat)
		r.Post("/api/chats/{id}/completions", s.handleCompletions)
		r.Get("/api/chats/{id}/messages/{mid}/variants", s.handleVariants)
		r.Post("/api/chats/{id}/messages/{mid}/activate", s.handleActivateVariant)
		r.Get("/api/prompts", s.handleListPrompts)
		r.Post("/api/prompts", s.handleCreatePrompt)
		r.Patch("/api/prompts/{id}", s.handleUpdatePrompt)
		r.Delete("/api/prompts/{id}", s.handleDeletePrompt)
		r.Get("/api/account", s.handleGetAccount)
		r.Patch("/api/account", s.handleUpdateAccount)
		r.Post("/api/temp-completions", s.handleTempCompletions)
		r.Get("/api/knowledge", s.handleListKnowledge)
		r.Post("/api/knowledge", s.handleCreateKnowledge)
		r.Delete("/api/knowledge/{id}", s.handleDeleteKnowledge)
		r.Get("/api/knowledge/{id}/files", s.handleListKnowledgeFiles)
		r.Post("/api/knowledge/{id}/files", s.handleUploadKnowledgeFile)
		r.Delete("/api/knowledge/files/{fid}", s.handleDeleteKnowledgeFile)
		r.Get("/api/memories", s.handleListMemories)
		r.Post("/api/memories", s.handleCreateMemory)
		r.Patch("/api/memories/{id}", s.handleUpdateMemory)
		r.Delete("/api/memories/{id}", s.handleDeleteMemory)
		r.Post("/api/tts", s.handleTTS)
		r.Post("/api/stt", s.handleSTT)
	})

	r.Group(func(r chi.Router) {
		r.Use(s.requireAdmin)
		r.Get("/api/admin/users", s.handleListUsers)
		r.Post("/api/admin/users", s.handleCreateUser)
		r.Patch("/api/admin/users/{id}", s.handleUpdateUser)
		r.Delete("/api/admin/users/{id}", s.handleDeleteUser)
		r.Get("/api/admin/providers", s.handleAdminProviders)
		r.Post("/api/admin/providers", s.handleCreateProvider)
		r.Patch("/api/admin/providers/{id}", s.handleUpdateProvider)
		r.Delete("/api/admin/providers/{id}", s.handleDeleteProvider)
		r.Post("/api/admin/providers/{id}/test", s.handleTestProvider)
		r.Get("/api/admin/settings", s.handleGetSettings)
		r.Put("/api/admin/settings", s.handlePutSettings)
		r.Get("/api/admin/groups", s.handleListGroups)
		r.Get("/api/admin/groups/{id}", s.handleGetGroup)
		r.Post("/api/admin/groups", s.handleCreateGroup)
		r.Patch("/api/admin/groups/{id}", s.handleUpdateGroup)
		r.Delete("/api/admin/groups/{id}", s.handleDeleteGroup)
		r.Get("/api/admin/models", s.handleListCustomModels)
		r.Post("/api/admin/models", s.handleCreateCustomModel)
		r.Patch("/api/admin/models/{id}", s.handleUpdateCustomModel)
		r.Delete("/api/admin/models/{id}", s.handleDeleteCustomModel)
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

// ------------------------------------------------------------- auth

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.open() || s.sessionUser(r) != nil {
			next.ServeHTTP(w, r)
			return
		}
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nicht authentifiziert"})
	})
}

func (s *Server) requireAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.open() {
			next.ServeHTTP(w, r)
			return
		}
		u := s.sessionUser(r)
		if u == nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "nicht authentifiziert"})
			return
		}
		if u.Role != "admin" {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "keine Admin-Berechtigung"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

// sessionUser löst das Session-Cookie gegen den Store auf, sonst nil.
func (s *Server) sessionUser(r *http.Request) *store.User {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil
	}
	u, err := s.st.GetSession(cookie.Value)
	if err != nil {
		return nil
	}
	return u
}

func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	name, _ := s.st.GetSetting("name", "aiui")
	defTheme, _ := s.st.GetSetting("defaultTheme", "dark")

	open := s.open()
	signupSetting, _ := s.st.GetSetting("signupEnabled", "true")
	ttsModel, _ := s.st.GetSetting("ttsModel", "")
	sttModel, _ := s.st.GetSetting("sttModel", "")
	role := ""
	userName := ""
	authed := open
	if open {
		role = "admin"
	}
	if u := s.sessionUser(r); u != nil {
		role = u.Role
		userName = u.Name
		authed = true
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"authRequired": !open,
		"authed":       authed,
		"role":         role,
		"name":         name,
		"defaultTheme": defTheme,
		"userName":     userName,
		"signup":       !open && signupSetting != "false",
		"webSearch":    s.webSearchURL() != "",
		"tts":          strings.TrimSpace(ttsModel) != "",
		"stt":          strings.TrimSpace(sttModel) != "",
	})
}

func (s *Server) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Username) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	u, hash, err := s.st.GetUserWithPassword(strings.TrimSpace(req.Username))
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Zugang oder Passwort falsch"})
		return
	}
	if !store.CheckPassword(req.Password, hash) {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "Zugang oder Passwort falsch"})
		return
	}
	token, err := s.st.CreateSession(u.ID, sessionTTL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	_ = s.st.TouchUser(u.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(sessionTTL),
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "role": u.Role})
}

// handleRegister erlaubt Selbst-Registrierung (wie bei Open WebUI), solange
// der Admin sie nicht deaktiviert hat; im offenen Modus gibt es keine Konten.
func (s *Server) handleRegister(w http.ResponseWriter, r *http.Request) {
	if s.open() {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Registrierung im offenen Modus nicht möglich"})
		return
	}
	if v, _ := s.st.GetSetting("signupEnabled", "true"); v == "false" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Registrierung deaktiviert"})
		return
	}
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	if strings.TrimSpace(req.Name) == "" || strings.TrimSpace(req.Email) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Name und E-Mail werden benötigt"})
		return
	}
	if len(req.Password) < 6 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Passwort zu kurz (mindestens 6 Zeichen)"})
		return
	}
	u, err := s.st.CreateUser(strings.TrimSpace(req.Name), strings.TrimSpace(req.Email), req.Password, "user")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	token, err := s.st.CreateSession(u.ID, sessionTTL)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Now().Add(sessionTTL),
	})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "role": u.Role})
}

func (s *Server) handleLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil && cookie.Value != "" {
		_ = s.st.DeleteSession(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: sessionCookie, Value: "", Path: "/", MaxAge: -1})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
