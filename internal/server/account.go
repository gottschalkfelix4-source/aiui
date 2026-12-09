package server

import (
	"net/http"
	"strings"

	"github.com/aiui/aiui/internal/store"
)

// handleGetAccount liefert das eigene Konto (Self-Service wie bei Open WebUI).
func (s *Server) handleGetAccount(w http.ResponseWriter, r *http.Request) {
	u := s.sessionUser(r)
	if u == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "kein Konto im offenen Modus"})
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// handleUpdateAccount ändert Name/E-Mail des eigenen Kontos und —
// nur mit korrektem aktuellem Passwort — das Passwort.
func (s *Server) handleUpdateAccount(w http.ResponseWriter, r *http.Request) {
	u := s.sessionUser(r)
	if u == nil {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "kein Konto im offenen Modus"})
		return
	}
	var req struct {
		Name            *string `json:"name"`
		Email           *string `json:"email"`
		CurrentPassword string  `json:"currentPassword"`
		NewPassword     string  `json:"newPassword"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	if req.Name != nil && strings.TrimSpace(*req.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Name fehlt"})
		return
	}
	if req.NewPassword != "" {
		hash, err := s.st.GetUserPasswordHash(u.ID)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if !store.CheckPassword(req.CurrentPassword, hash) {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "aktuelles Passwort falsch"})
			return
		}
		if len(req.NewPassword) < 6 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "neues Passwort zu kurz (mindestens 6 Zeichen)"})
			return
		}
	}
	var newPw *string
	if req.NewPassword != "" {
		newPw = &req.NewPassword
	}
	updated, err := s.st.UpdateUser(u.ID, req.Name, req.Email, nil, newPw)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
