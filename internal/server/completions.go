package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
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
	TopP        *float64 `json:"topP"`
	MaxTokens   *int     `json:"maxTokens"`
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
	model := chat.Model
	if req.Model != "" {
		model = req.Model
	}
	if model == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Modell gesetzt"})
		return
	}
	if !s.modelAllowedFor(r, model) {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "Modell für dich nicht freigeschaltet"})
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
	// RAG: bei angehängten Wissensbasen die nächstliegendsten Chunks als
	// System-Kontext einfügen. Embedding-Fehler sind stillschweigend toleriert:
	// der Chat läuft dann ohne Kontext weiter.
	if len(chat.KnowledgeIDs) > 0 {
		query := ""
		for i := len(ctxMsgs) - 1; i >= 0; i-- {
			if ctxMsgs[i].Role == "user" {
				query = ctxMsgs[i].Content
				break
			}
		}
		if query != "" {
			if vecs, err := s.embedTexts(r.Context(), []string{query}); err == nil && len(vecs) > 0 {
				if chunks, err := s.st.SearchKnowledge(chat.KnowledgeIDs, vecs[0], 3); err == nil && len(chunks) > 0 {
					apiMsgs = append(apiMsgs, provider.ChatMessage{
						Role:    "system",
						Content: "Kontext aus Wissensbasen — nutze ihn, wenn er die Frage beantwortet:\n---\n" + strings.Join(chunks, "\n---\n"),
					})
				}
			}
		}
	}
	// Websuche: bei aktivem Chat-Toggle die Top-Treffer einer SearxNG-Instanz
	// als System-Kontext einfügen. Fehler werden stillschweigend toleriert:
	// der Chat läuft dann ohne Suchergebnisse weiter.
	if chat.WebSearch && s.webSearchURL() != "" {
		query := ""
		for i := len(ctxMsgs) - 1; i >= 0; i-- {
			if ctxMsgs[i].Role == "user" {
				query = ctxMsgs[i].Content
				break
			}
		}
		if query != "" {
			if results, err := s.performWebSearch(r.Context(), query); err == nil && len(results) > 0 {
				lines := make([]string, 0, len(results))
				for _, res := range results {
					content := strings.TrimSpace(res.Content)
					if runes := []rune(content); len(runes) > 300 {
						content = string(runes[:300]) + "…"
					}
					line := "- " + res.Title + " (" + res.URL + ")"
					if content != "" {
						line += ": " + content
					}
					lines = append(lines, line)
				}
				apiMsgs = append(apiMsgs, provider.ChatMessage{
					Role:    "system",
					Content: "Web-Suchergebnisse — nutze sie als Quellen und zitiere die URLs:\n" + strings.Join(lines, "\n"),
				})
			}
		}
	}

	// Memory: Merknotizen des Nutzers als System-Kontext (wie bei Open WebUI).
	if mems, err := s.st.ListMemories(s.memoryUserID(r)); err == nil && len(mems) > 0 {
		lines := make([]string, 0, len(mems))
		for _, m := range mems {
			lines = append(lines, "- "+m.Content)
		}
		apiMsgs = append(apiMsgs, provider.ChatMessage{
			Role:    "system",
			Content: "Gedächtnis über den Nutzer — berücksichtige diese Fakten:\n" + strings.Join(lines, "\n"),
		})
	}
	if req.Prefill != "" {
		// Assistant-Prefill: letzter Turn ist der Anfang der Antwort; das
		// Modell continuation ab diesem Präfix (ChatML-kompatibel).
		apiMsgs = append(apiMsgs, provider.ChatMessage{Role: "assistant", Content: req.Prefill})
	}

	// Parameter: Request > Chat-Einstellung; 0/nil = Anbieter-Default.
	temp := req.Temperature
	if temp == nil && chat.Temperature > 0 {
		temp = &chat.Temperature
	}
	topP := req.TopP
	if topP == nil && chat.TopP > 0 {
		topP = &chat.TopP
	}
	maxTokens := 0
	if req.MaxTokens != nil {
		maxTokens = *req.MaxTokens
	} else if chat.MaxTokens > 0 {
		maxTokens = chat.MaxTokens
	}

	client := provider.NewClient(s.providerConfig(pEntry))
	resp, err := client.ChatCompletionStream(r.Context(), provider.ChatRequest{
		Model:       model,
		Messages:    apiMsgs,
		Temperature: temp,
		TopP:        topP,
		MaxTokens:   maxTokens,
		Stream:      true,
	})
	if err != nil {
		s.failAssistant(assistant.ID, req.Prefill, err.Error())
		sseEvent(w, flusher, "error", map[string]string{"message": err.Error()})
		return
	}
	defer resp.Body.Close()

	full, streamErr := streamDeltas(w, flusher, resp.Body, req.Prefill)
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
		_, _ = s.st.UpdateChat(chat.ID, store.ChatPatch{Title: &title})
	}
}

// streamDeltas liest die Provider-Antwort ein und streamt sie als SSE-Events
// (delta …, error). Rückgabe: der volle Text (inkl. Prefill) und ein
// Stream-Fehler (leer = sauber beendet).
func streamDeltas(w http.ResponseWriter, f http.Flusher, body io.Reader, prefill string) (string, string) {
	full := prefill
	scanner := bufio.NewScanner(body)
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
			sseEvent(w, f, "delta", map[string]string{"content": delta})
		}
	}
	if scanErr := scanner.Err(); scanErr != nil && streamErr == "" {
		streamErr = scanErr.Error()
	}
	return full, streamErr
}

func sseEvent(w http.ResponseWriter, f http.Flusher, event string, data any) {
	b, err := json.Marshal(data)
	if err != nil {
		return
	}
	fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, b)
	f.Flush()
}
