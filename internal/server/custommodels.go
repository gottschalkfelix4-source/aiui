package server

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/store"
)

// ------------------------------------------------------- eigene Modelle

func (s *Server) handleListCustomModels(w http.ResponseWriter, _ *http.Request) {
	models, err := s.st.ListCustomModels()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if models == nil {
		models = []store.CustomModel{}
	}
	writeJSON(w, http.StatusOK, models)
}

func (s *Server) handleCreateCustomModel(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ProviderID string `json:"providerId"`
		ModelID    string `json:"modelId"`
		Name       string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	req.ProviderID = strings.TrimSpace(req.ProviderID)
	req.ModelID = strings.TrimSpace(req.ModelID)
	req.Name = strings.TrimSpace(req.Name)
	if req.ProviderID == "" || req.ModelID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Anbieter und Modell-ID werden benötigt"})
		return
	}
	if _, err := s.st.GetProvider(req.ProviderID); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Anbieter nicht gefunden"})
		return
	}
	if req.Name == "" {
		req.Name = req.ModelID
	}
	cm, err := s.st.CreateCustomModel(req.ProviderID, req.ModelID, req.Name)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, cm)
}

// handleUpdateCustomModel ändert die angegebenen Felder (Anbieter, Modell-ID,
// Anzeigename); leer gelassene Felder bleiben unverändert.
func (s *Server) handleUpdateCustomModel(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		ProviderID *string `json:"providerId"`
		ModelID    *string `json:"modelId"`
		Name       *string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	cur, err := s.st.GetCustomModel(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	providerID := cur.ProviderID
	if req.ProviderID != nil {
		providerID = strings.TrimSpace(*req.ProviderID)
		if _, err := s.st.GetProvider(providerID); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Anbieter nicht gefunden"})
			return
		}
	}
	modelID := cur.ModelID
	if req.ModelID != nil {
		modelID = strings.TrimSpace(*req.ModelID)
		if modelID == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Modell-ID darf nicht leer sein"})
			return
		}
	}
	name := cur.Name
	if req.Name != nil {
		if n := strings.TrimSpace(*req.Name); n != "" {
			name = n
		}
	}
	cm, err := s.st.UpdateCustomModel(id, &providerID, &modelID, &name)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, cm)
}

func (s *Server) handleDeleteCustomModel(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteCustomModel(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
