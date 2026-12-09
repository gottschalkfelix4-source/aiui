package server

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/store"
)

// memoryUserID liefert die Nutzer-ID für Memories: im offenen Modus (keine
// Konten) synthetisch "local", sonst die ID der Session.
func (s *Server) memoryUserID(r *http.Request) string {
	if u := s.sessionUser(r); u != nil {
		return u.ID
	}
	return "local"
}

func (s *Server) handleListMemories(w http.ResponseWriter, r *http.Request) {
	mems, err := s.st.ListMemories(s.memoryUserID(r))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if mems == nil {
		mems = []store.Memory{}
	}
	writeJSON(w, http.StatusOK, mems)
}

func (s *Server) handleCreateMemory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Content) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "leerer Eintrag"})
		return
	}
	m, err := s.st.CreateMemory(s.memoryUserID(r), strings.TrimSpace(req.Content))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, m)
}

func (s *Server) handleUpdateMemory(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Content string `json:"content"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Content) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "leerer Eintrag"})
		return
	}
	m, err := s.st.UpdateMemory(chi.URLParam(r, "id"), strings.TrimSpace(req.Content))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, m)
}

func (s *Server) handleDeleteMemory(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteMemory(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}
