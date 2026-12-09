package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/store"
)

// ---------------------------------------------------------------- gruppen

func (s *Server) handleListGroups(w http.ResponseWriter, _ *http.Request) {
	groups, err := s.st.ListGroups()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if groups == nil {
		groups = []store.Group{}
	}
	writeJSON(w, http.StatusOK, groups)
}

func (s *Server) handleGetGroup(w http.ResponseWriter, r *http.Request) {
	g, err := s.st.GetGroup(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleCreateGroup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	g, err := s.st.CreateGroup(req.Name)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, g)
}

// handleUpdateGroup benennt eine Gruppe um und/oder ersetzt ihre
// Mitglieder-/Modell-Listen (nur angegebene Felder werden geändert).
func (s *Server) handleUpdateGroup(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Name    *string   `json:"name"`
		Members *[]string `json:"members"`
		Models  *[]string `json:"models"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	if req.Name != nil {
		if _, err := s.st.UpdateGroupName(id, *req.Name); err != nil {
			writeErr(w, err)
			return
		}
	}
	if req.Members != nil {
		if err := s.st.SetGroupMembers(id, *req.Members); err != nil {
			writeErr(w, err)
			return
		}
	}
	if req.Models != nil {
		if err := s.st.SetGroupModels(id, *req.Models); err != nil {
			writeErr(w, err)
			return
		}
	}
	g, err := s.st.GetGroup(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, g)
}

func (s *Server) handleDeleteGroup(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteGroup(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ------------------------------------------------------- Modell-Berechtigungen

// modelAllowedFor prüft, ob der requester das Modell nutzen darf: offener
// Modus und Admins dürfen alles, sonst greifen die Gruppen-Freischalten.
func (s *Server) modelAllowedFor(r *http.Request, model string) bool {
	if s.open() {
		return true
	}
	u := s.sessionUser(r)
	if u == nil || u.Role == "admin" {
		return true
	}
	ok, err := s.st.UserAllowedModel(u.ID, model)
	return err == nil && ok
}

// filterModels schränkt eine Modelliste auf die für den requester
// freigeschalteten Modelle ein (Admins/offener Modus: unverändert).
func (s *Server) filterModels(r *http.Request, models []string) []string {
	if s.open() {
		return models
	}
	u := s.sessionUser(r)
	if u == nil || u.Role == "admin" {
		return models
	}
	out := make([]string, 0, len(models))
	for _, m := range models {
		if ok, err := s.st.UserAllowedModel(u.ID, m); err == nil && ok {
			out = append(out, m)
		}
	}
	return out
}
