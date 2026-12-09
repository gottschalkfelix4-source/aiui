package server

import (
	"net/http"

	"github.com/aiui/aiui/internal/provider"
)

type tempMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type tempCompletionRequest struct {
	Messages   []tempMessage `json:"messages"`
	System     string        `json:"system"`
	Prefill    string        `json:"prefill"`
	ProviderID string        `json:"providerId"`
	Model      string        `json:"model"`
}

// handleTempCompletions streamt eine Completion für temporäre Chats:
// der Verlauf kommt im Request mit, nichts wird persistiert (wie die
// temporary chats von Open WebUI — nach Reload sind sie weg).
func (s *Server) handleTempCompletions(w http.ResponseWriter, r *http.Request) {
	var req tempCompletionRequest
	if err := decodeJSON(r, &req); err != nil || len(req.Messages) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}

	providerID := req.ProviderID
	if providerID == "" {
		if rows, err := s.st.ListProviders(); err == nil && len(rows) == 1 {
			providerID = rows[0].ID
		}
	}
	pEntry, pErr := s.st.GetProvider(providerID)
	if pErr != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unbekannter Provider: " + providerID})
		return
	}
	model := req.Model
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Modell gesetzt"})
		return
	}
	if !s.modelAllowedFor(r, model) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Modell für dich nicht freigeschaltet"})
		return
	}

	apiMsgs := make([]provider.ChatMessage, 0, len(req.Messages)+2)
	if req.System != "" {
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		if m.Role != "user" && m.Role != "assistant" {
			continue
		}
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: m.Role, Content: m.Content})
	}
	if req.Prefill != "" {
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: "assistant", Content: req.Prefill})
	}

	flusher, ok := w.(http.Flusher)
	if !ok {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Streaming nicht unterstützt"})
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	client := provider.NewClient(s.providerConfig(pEntry))
	resp, err := client.ChatCompletionStream(r.Context(), provider.ChatRequest{
		Model:    model,
		Messages: apiMsgs,
		Stream:   true,
	})
	if err != nil {
		sseEvent(w, flusher, "error", map[string]string{"message": err.Error()})
		return
	}
	defer resp.Body.Close()

	full, streamErr := streamDeltas(w, flusher, resp.Body, req.Prefill)
	if streamErr != "" {
		sseEvent(w, flusher, "error", map[string]string{"message": streamErr})
		return
	}
	sseEvent(w, flusher, "done", map[string]any{
		"messageId": "",
		"content":   full,
		"model":     model,
		"error":     "",
	})
}
