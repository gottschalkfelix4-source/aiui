package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/provider"
	"github.com/aiui/aiui/internal/store"
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func decodeJSON(r *http.Request, v any) error {
	return json.NewDecoder(r.Body).Decode(v)
}

// ------------------------------------------------------------- providers

type customModelEntry struct {
	ModelID string `json:"modelId"`
	Name    string `json:"name"`
}

type providerInfo struct {
	ID      string             `json:"id"`
	Name    string             `json:"name"`
	Models  []string           `json:"models"`
	Custom  []customModelEntry `json:"custom,omitempty"`
	Error   string             `json:"error,omitempty"`
	HasAuth bool               `json:"hasKey"`
}

func (s *Server) handleProviders(w http.ResponseWriter, r *http.Request) {
	rows, err := s.st.ListProviders()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	customs, err := s.st.ListCustomModels()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	byProvider := map[string][]store.CustomModel{}
	for _, cm := range customs {
		byProvider[cm.ProviderID] = append(byProvider[cm.ProviderID], cm)
	}
	out := make([]providerInfo, 0, len(rows))
	for _, p := range rows {
		info := providerInfo{ID: p.ID, Name: p.Name, HasAuth: p.APIKey != ""}
		ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
		models, err := provider.NewClient(s.providerConfig(&p)).ListModels(ctx)
		cancel()
		if err != nil {
			info.Error = err.Error()
			info.Models = []string{}
		} else {
			// Eigene Modelle (Admin-gepflegt) erscheinen mit ihrem Anzeigenamen
			// und überschreiben gleiche IDs aus der Provider-Liste (wie bei
			// Open WebUI); auch für sie gelten die Gruppen-Freischalten.
			covered := map[string]bool{}
			for _, cm := range byProvider[p.ID] {
				if !s.modelAllowedFor(r, cm.ModelID) {
					continue
				}
				covered[cm.ModelID] = true
				info.Custom = append(info.Custom, customModelEntry{ModelID: cm.ModelID, Name: cm.Name})
			}
			rest := make([]string, 0, len(models))
			for _, m := range models {
				if !covered[m] {
					rest = append(rest, m)
				}
			}
			// Normale Nutzer sehen nur ihre freigeschalteten Modelle
			// (Gruppen-Berechtigungen wie bei Open WebUI).
			info.Models = s.filterModels(r, rest)
		}
		out = append(out, info)
	}
	writeJSON(w, http.StatusOK, out)
}

// ----------------------------------------------------------------- chats

func (s *Server) handleListChats(w http.ResponseWriter, _ *http.Request) {
	chats, err := s.st.ListChats()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if chats == nil {
		chats = []store.Chat{}
	}
	writeJSON(w, http.StatusOK, chats)
}

// handleSearchChats liefert Chats, deren Titel oder aktiver Inhalt den
// Suchtext enthalten (Sidebar-Suche, wie bei Open WebUI).
func (s *Server) handleSearchChats(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if q == "" {
		writeJSON(w, http.StatusOK, []store.Chat{})
		return
	}
	chats, err := s.st.SearchChats(q)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if chats == nil {
		chats = []store.Chat{}
	}
	writeJSON(w, http.StatusOK, chats)
}

func (s *Server) handleCreateChat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Title        string `json:"title"`
		SystemPrompt string `json:"systemPrompt"`
		ProviderID   string `json:"providerId"`
		Model        string `json:"model"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	c, err := s.st.CreateChat(req.Title, req.SystemPrompt, req.ProviderID, req.Model)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, c)
}

type chatDetail struct {
	Chat          store.Chat      `json:"chat"`
	Messages      []store.Message `json:"messages"`
	VariantCounts map[string]int  `json:"variantCounts"`
}

func (s *Server) chatDetail(chatID string) (chatDetail, error) {
	var d chatDetail
	c, err := s.st.GetChat(chatID)
	if err != nil {
		return d, err
	}
	msgs, err := s.st.ActivePath(chatID)
	if err != nil {
		return d, err
	}
	counts, err := s.st.VariantCounts(chatID)
	if err != nil {
		return d, err
	}
	if msgs == nil {
		msgs = []store.Message{}
	}
	d.Chat = *c
	d.Messages = msgs
	d.VariantCounts = counts
	return d, nil
}

func (s *Server) handleGetChat(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	d, err := s.chatDetail(id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func (s *Server) handleUpdateChat(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	var req struct {
		Title        *string   `json:"title"`
		SystemPrompt *string   `json:"systemPrompt"`
		ProviderID   *string   `json:"providerId"`
		Model        *string   `json:"model"`
		Temperature  *float64  `json:"temperature"`
		TopP         *float64  `json:"topP"`
		MaxTokens    *int      `json:"maxTokens"`
		Pinned       *bool     `json:"pinned"`
		Archived     *bool     `json:"archived"`
		KnowledgeIDs *[]string `json:"knowledgeIds"`
		WebSearch    *bool     `json:"webSearch"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	c, err := s.st.UpdateChat(id, store.ChatPatch{
		Title:        req.Title,
		SystemPrompt: req.SystemPrompt,
		ProviderID:   req.ProviderID,
		Model:        req.Model,
		Temperature:  req.Temperature,
		TopP:         req.TopP,
		MaxTokens:    req.MaxTokens,
		Pinned:       req.Pinned,
		Archived:     req.Archived,
		KnowledgeIDs: req.KnowledgeIDs,
		WebSearch:    req.WebSearch,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

func (s *Server) handleDeleteChat(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteChat(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// -------------------------------------------------------------- variants

func (s *Server) handleVariants(w http.ResponseWriter, r *http.Request) {
	chatID := chi.URLParam(r, "id")
	msgID := chi.URLParam(r, "mid")
	vars, err := s.st.Variants(chatID, msgID)
	if err != nil {
		writeErr(w, err)
		return
	}
	if vars == nil {
		vars = []store.Message{}
	}
	writeJSON(w, http.StatusOK, vars)
}

func (s *Server) handleActivateVariant(w http.ResponseWriter, r *http.Request) {
	chatID := chi.URLParam(r, "id")
	msgID := chi.URLParam(r, "mid")
	target, err := s.st.GetMessage(msgID)
	if err != nil || target.ChatID != chatID {
		writeErr(w, err)
		return
	}
	siblings, err := s.st.Variants(chatID, msgID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	for _, sib := range siblings {
		if sib.ID != msgID && sib.Active {
			if err := s.st.SetActive(sib.ID, false); err != nil {
				writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
				return
			}
		}
	}
	if err := s.st.SetActive(msgID, true); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	d, err := s.chatDetail(chatID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, d)
}

func writeErr(w http.ResponseWriter, err error) {
	if errors.Is(err, store.ErrNotFound) {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "nicht gefunden"})
		return
	}
	writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}
