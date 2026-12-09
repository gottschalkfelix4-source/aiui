package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/store"
)

// promptUser liefert die Besitzer-Kennung für Prompt-Zugriffe: im offenen
// Modus (keine User) eine feste Kennung, damit eigene nicht-globale Prompts
// trotzdem vom globalen Marker (user_id "") unterscheidbar bleiben.
func (s *Server) promptUser(r *http.Request) string {
	if u := s.sessionUser(r); u != nil {
		return u.ID
	}
	return "open"
}

// isAdminReq: Admin im Auth-Modus; im offenen Modus gilt jeder als Admin.
func (s *Server) isAdminReq(r *http.Request) bool {
	if s.open() {
		return true
	}
	u := s.sessionUser(r)
	return u != nil && u.Role == "admin"
}

func (s *Server) handleListPrompts(w http.ResponseWriter, r *http.Request) {
	prompts, err := s.st.ListPrompts(s.promptUser(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if prompts == nil {
		prompts = []store.Prompt{}
	}
	writeJSON(w, http.StatusOK, prompts)
}

func (s *Server) handleCreatePrompt(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title       string `json:"title"`
		Description string `json:"description"`
		Content     string `json:"content"`
		Global      bool   `json:"global"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	if req.Title == "" || req.Content == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Titel und Inhalt sind Pflicht"})
		return
	}
	userID := s.promptUser(r)
	if req.Global {
		// Nur Admins dürfen globale Prompts anlegen.
		if !s.isAdminReq(r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "keine Admin-Berechtigung"})
			return
		}
		userID = ""
	}
	p, err := s.st.CreatePrompt(userID, req.Title, req.Description, req.Content)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, p)
}

// mayEditPrompt: eigene Prompts darf jeder ändern; globale nur Admins.
func (s *Server) mayEditPrompt(r *http.Request, p *store.Prompt) bool {
	if p.Global {
		return s.isAdminReq(r)
	}
	return s.promptUser(r) == p.UserID
}

func (s *Server) handleUpdatePrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.st.GetPrompt(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.mayEditPrompt(r, p) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "keine Berechtigung"})
		return
	}
	var req struct {
		Title       *string `json:"title"`
		Description *string `json:"description"`
		Content     *string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	updated, err := s.st.UpdatePrompt(p.ID, store.PromptPatch{
		Title:       req.Title,
		Description: req.Description,
		Content:     req.Content,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleDeletePrompt(w http.ResponseWriter, r *http.Request) {
	p, err := s.st.GetPrompt(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if !s.mayEditPrompt(r, p) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "keine Berechtigung"})
		return
	}
	if err := s.st.DeletePrompt(p.ID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
