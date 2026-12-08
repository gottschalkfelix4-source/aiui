package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/provider"
	"github.com/aiui/aiui/internal/store"
)

type completionRequest struct {
	Content     string   `json:"content"`
	Prefill     string   `json:"prefill"`
	MessageID   string   `json:"messageId"`
	ProviderID  string   `json:"providerId"`
	Model       string   `json:"model"`
	Temperature *float64 `json:"temperature"`
}

// handleCompletions sends a message (or regenerates/edits an existing one)
// and streams the answer as SSE events: `delta`, `done`, `error`.
func (s *Server) handleCompletions(w http.ResponseWriter, r *http.Request) {
	chatID := chi.URLParam(r, "id")
	chat, err := s.st.GetChat(chatID)
	if err != nil {
		writeErr(w, err)
		return
	}

	var req completionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}

	// Provider/Modell auflösen: Request > Chat > einziger konfigurierter Provider.
	providerID := chat.ProviderID
	if req.ProviderID != "" {
		providerID = req.ProviderID
	}
	if providerID == "" && len(s.cfg.Providers) == 1 {
		providerID = s.cfg.Providers[0].ID
	}
	pEntry, ok := s.providers[providerID]
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unbekannter Provider: " + providerID})
		return
	}
	model := chat.Model
	if req.Model != "" {
		model = req.Model
	}
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Modell gesetzt"})
		return
	}

	// Modus bestimmen: send (neue Nachricht), regenerate (Assistant-Antwort
	// neu erzeugen) oder edit (User-Nachricht geändert). Die ersetzte
	// Nachricht wird deaktiviert; ihr Folgeverlauf hängt damit vom aktiven
	// Pfad ab und bleibt als Variante erhalten.
	baseID := ""
	mode := "send"
	if req.MessageID == "" {
		if strings.TrimSpace(req.Content) == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "leere Nachricht"})
			return
		}
		if last, err := s.st.LastActiveMessage(chatID); err == nil && last != nil {
			baseID = last.ID
		}
	} else {
		m, err := s.st.GetMessage(req.MessageID)
		if err != nil || m.ChatID != chatID {
			writeErr(w, err)
			return
		}
		baseID = m.ParentID
		if err := s.st.SetActive(m.ID, false); err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		if m.Role == "assistant" {
			mode = "regenerate"
		} else {
			mode = "edit"
			if strings.TrimSpace(req.Content) == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "leere Nachricht"})
				return
			}
		}
	}

	// Kontext: aktiver Pfad bis baseID inklusiv.
	ctxMsgs, err := s.pathUpTo(chatID, baseID)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// Neue User-Nachricht anlegen (send + edit).
	var newUserID string
	if mode != "regenerate" {
		um, err := s.st.AddMessage(chatID, baseID, "user", req.Content, "")
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
			return
		}
		newUserID = um.ID
		ctxMsgs = append(ctxMsgs, *um)
		s.maybeSetTitle(chat, um.Content)
	}

	// Assistant-Platzhalter anlegen.
	assistantParent := baseID
	if newUserID != "" {
		assistantParent = newUserID
	}
	assistant, err := s.st.AddMessage(chatID, assistantParent, "assistant", "", model)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	// SSE-Kopf setzen – ab hier wird gestreamt.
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

	// API-Nachrichten zusammenstellen.
	apiMsgs := make([]provider.ChatMessage, 0, len(ctxMsgs)+2)
	if chat.SystemPrompt != "" {
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: "system", Content: chat.SystemPrompt})
	}
	for _, m := range ctxMsgs {
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: m.Role, Content: m.Content})
	}
	if req.Prefill != "" {
		// Assistant-Prefill: letzter Turn ist der Anfang der Antwort; das
		// Modell continuation ab diesem Präfix (ChatML-kompatibel).
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: "assistant", Content: req.Prefill})
	}

	client := provider.NewClient(pEntry.info)
	resp, err := client.ChatCompletionStream(r.Context(), provider.ChatRequest{
		Model:       model,
		Messages:    apiMsgs,
		Temperature: req.Temperature,
		Stream:      true,
	})
	if err != nil {
		s.failAssistant(assistant.ID, req.Prefill, err.Error())
		sseEvent(w, flusher, "error", map[string]string{"message": err.Error()})
		return
	}
	defer resp.Body.Close()

	full := req.Prefill
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	streamErr := ""
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "[DONE]" {
			break
		}
		var chunk struct {
			Choices []struct {
				Delta struct {
					Content string `json:"content"`
				} `json:"delta"`
				Error *struct {
					Message string `json:"message"`
				} `json:"error"`
			} `json:"choices"`
		}
		if err := json.Unmarshal([]byte(payload), &chunk); err != nil {
			continue
		}
		if len(chunk.Choices) == 0 {
			continue
		}
		if chunk.Choices[0].Error != nil {
			streamErr = chunk.Choices[0].Error.Message
			continue
		}
		if delta := chunk.Choices[0].Delta.Content; delta != "" {
			full += delta
			sseEvent(w, flusher, "delta", map[string]string{"content": delta})
		}
	}
	if scanErr := scanner.Err(); scanErr != nil && streamErr == "" {
		streamErr = scanErr.Error()
	}

	if streamErr != "" {
		s.failAssistant(assistant.ID, full, streamErr)
		sseEvent(w, flusher, "error", map[string]string{"message": streamErr})
		return
	}

	if err := s.st.UpdateMessage(assistant.ID, full, model, ""); err != nil {
		streamErr = err.Error()
	}
	sseEvent(w, flusher, "done", map[string]any{
		"messageId": assistant.ID,
		"content":   full,
		"model":     model,
		"error":     streamErr,
	})
}

// pathUpTo returns the active message chain from the root up to and
// including the message with the given id ("" = leerer Kontext).
func (s *Server) pathUpTo(chatID, untilID string) ([]store.Message, error) {
	path, err := s.st.ActivePath(chatID)
	if err != nil {
		return nil, err
	}
	if untilID == "" {
		return nil, nil
	}
	for i, m := range path {
		if m.ID == untilID {
			return path[:i+1], nil
		}
	}
	return nil, nil
}

func (s *Server) failAssistant(messageID, contentSoFar, errMsg string) {
	_ = s.st.UpdateMessage(messageID, contentSoFar, "", errMsg)
}

func (s *Server) maybeSetTitle(chat *store.Chat, content string) {
	if chat.Title != "Neuer Chat" {
		return
	}
	title := strings.TrimSpace(strings.ReplaceAll(content, "\n", " "))
	if runes := []rune(title); len(runes) > 60 {
		title = string(runes[:60]) + "…"
	}
	if title != "" {
		_, _ = s.st.UpdateChat(chat.ID, &title, nil, nil, nil)
	}
}

func sseEvent(w http.ResponseWriter, f http.Flusher, event string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	f.Flush()
}
