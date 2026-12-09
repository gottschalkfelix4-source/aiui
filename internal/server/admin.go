package server

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/config"
	"github.com/aiui/aiui/internal/provider"
	"github.com/aiui/aiui/internal/store"
)

func (s *Server) providerConfig(p *store.ProviderRow) config.Provider {
	return config.Provider{ID: p.ID, Name: p.Name, BaseURL: p.BaseURL, APIKey: p.APIKey}
}

// ------------------------------------------------------------------- users

func (s *Server) handleListUsers(w http.ResponseWriter, _ *http.Request) {
	users, err := s.st.ListUsers()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if users == nil {
		users = []store.User{}
	}
	writeJSON(w, http.StatusOK, users)
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	u, err := s.st.CreateUser(req.Name, req.Email, req.Password, req.Role)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, u)
}

// remainingAdmins zählt die Admin-Kontos außer dem mit der gegebenen ID.
func (s *Server) remainingAdmins(id string) (int, error) {
	users, err := s.st.ListUsers()
	if err != nil {
		return 0, err
	}
	n := 0
	for _, u := range users {
		if u.Role == "admin" && u.ID != id {
			n++
		}
	}
	return n, nil
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name     *string `json:"name"`
		Email    *string `json:"email"`
		Role     *string `json:"role"`
		Password *string `json:"password"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	target, err := s.st.GetUser(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	// Der letzte Admin darf seine Rolle nicht verlieren, sonst kann
	// niemand mehr verwalten.
	if target.Role == "admin" && req.Role != nil && *req.Role != "admin" {
		remaining, err := s.remainingAdmins(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if remaining == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Der letzte Admin kann seine Rolle nicht verlieren"})
			return
		}
	}
	u, err := s.st.UpdateUser(id, req.Name, req.Email, req.Role, req.Password)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, u)
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if cur := s.sessionUser(r); cur != nil && cur.ID == id {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Das eigene Konto kann nicht gelöscht werden"})
		return
	}
	target, err := s.st.GetUser(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if target.Role == "admin" {
		remaining, err := s.remainingAdmins(id)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if remaining == 0 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Der letzte Admin kann nicht gelöscht werden"})
			return
		}
	}
	if err := s.st.DeleteUser(id); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ---------------------------------------------------------------- providers

func (s *Server) handleAdminProviders(w http.ResponseWriter, _ *http.Request) {
	ps, err := s.st.ListProviders()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if ps == nil {
		ps = []store.ProviderRow{}
	}
	writeJSON(w, http.StatusOK, ps)
}

func (s *Server) handleCreateProvider(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name    string `json:"name"`
		BaseURL string `json:"baseUrl"`
		APIKey  string `json:"apiKey"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	p, err := s.st.CreateProvider("", req.Name, req.BaseURL, req.APIKey)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

func (s *Server) handleUpdateProvider(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name    *string `json:"name"`
		BaseURL *string `json:"baseUrl"`
		APIKey  *string `json:"apiKey"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	p, err := s.st.UpdateProvider(id, req.Name, req.BaseURL, req.APIKey)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

func (s *Server) handleDeleteProvider(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteProvider(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// handleTestProvider fragt die Modelliste des Anbieters ab und meldet
// Fehler als 200-Antwort mit Fehlerfeld (Anzeige im Admin-Panel).
func (s *Server) handleTestProvider(w http.ResponseWriter, r *http.Request) {
	p, err := s.st.GetProvider(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	models, err := provider.NewClient(s.providerConfig(p)).ListModels(ctx)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"error": err.Error(), "models": []string{}})
		return
	}
	if models == nil {
		models = []string{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"models": models, "error": ""})
}

// ---------------------------------------------------------------- settings

// settingKeys sind die vom Admin-Panel pflegbaren Einstellungen.
var settingKeys = map[string]bool{"name": true, "defaultTheme": true, "signupEnabled": true, "embeddingModel": true, "webSearchUrl": true, "ttsModel": true, "sttModel": true}

func (s *Server) handleGetSettings(w http.ResponseWriter, _ *http.Request) {
	all, err := s.st.AllSettings()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if all == nil {
		all = map[string]string{}
	}
	writeJSON(w, http.StatusOK, all)
}

func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var req map[string]string
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	for k, v := range req {
		if !settingKeys[k] {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Unbekannte Einstellung: " + k})
			return
		}
		if k == "defaultTheme" && v != "light" && v != "dark" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "defaultTheme muss light oder dark sein"})
			return
		}
		if len(v) > 200 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Wert zu lang"})
			return
		}
		if err := s.st.SetSetting(k, strings.TrimSpace(v)); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
	}
	all, err := s.st.AllSettings()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if all == nil {
		all = map[string]string{}
	}
	writeJSON(w, http.StatusOK, all)
}
