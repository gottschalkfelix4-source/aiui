package server

import (
	"bufio"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/aiui/aiui/internal/config"
	"github.com/aiui/aiui/internal/store"
)

// capturedRequest ist die beim Mock-Provider ankommende Anfrage (nur die
// relevanten Felder).
type capturedRequest struct {
	Model    string `json:"model"`
	Messages []struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	} `json:"messages"`
	Stream bool `json:"stream"`
}

// mockProvider ist ein Mock eines OpenAI-kompatiblen Backends.
type mockProvider struct {
	mu       sync.Mutex
	requests []capturedRequest
	chunks   []string // Delta-Texte, die gestreamt werden
}

func (m *mockProvider) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/models", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"data":[{"id":"test-model"},{"id":"other-model"}]}`)
	})
	mux.HandleFunc("/v1/embeddings", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Model string   `json:"model"`
			Input []string `json:"input"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Deterministische Beutel-Wörter-Vektoren: ähnliche Texte teilen
		// Ranen und werden über die Cosine-Ähnlichkeit gefunden.
		const dim = 64
		out := make([]map[string]any, 0, len(req.Input))
		for i, text := range req.Input {
			vec := make([]float64, dim)
			for _, rune := range text {
				vec[int(rune)%dim] += 1
			}
			out = append(out, map[string]any{"object": "embedding", "index": i, "embedding": vec})
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"data": out})
	})
	mux.HandleFunc("/v1/audio/speech", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "audio/wav")
		fmt.Fprint(w, "RIFFMockAudioWav")
	})
	mux.HandleFunc("/v1/audio/transcriptions", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"text":"Mock-Transkript"}`)
	})
	mux.HandleFunc("/v1/chat/completions", func(w http.ResponseWriter, r *http.Request) {
		var req capturedRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		m.mu.Lock()
		m.requests = append(m.requests, req)
		chunks := append([]string(nil), m.chunks...)
		m.mu.Unlock()

		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		for _, c := range chunks {
			payload, _ := json.Marshal(map[string]any{
				"choices": []any{map[string]any{"delta": map[string]string{"content": c}}},
			})
			fmt.Fprintf(w, "data: %s\n\n", payload)
			if flusher != nil {
				flusher.Flush()
			}
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
		if flusher != nil {
			flusher.Flush()
		}
	})
	return mux
}

func (m *mockProvider) lastRequest(t *testing.T) capturedRequest {
	t.Helper()
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.requests) == 0 {
		t.Fatal("erwartet mindestens eine Provider-Anfrage")
	}
	return m.requests[len(m.requests)-1]
}

func newTestServer(t *testing.T, mp *mockProvider) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(mp.handler())
	t.Cleanup(ts.Close)

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	cfg := config.Config{
		Providers: []config.Provider{{
			ID:      "mock",
			Name:    "Mock",
			BaseURL: ts.URL + "/v1",
		}},
	}
	srv := httptest.NewServer(New(cfg, st).Routes())
	t.Cleanup(srv.Close)
	return srv
}

func newChat(t *testing.T, srvURL string) store.Chat {
	t.Helper()
	resp := postJSON(t, srvURL+"/api/chats", map[string]any{
		"model": "test-model", "providerId": "mock",
	})
	defer resp.Body.Close()
	var c store.Chat
	if err := json.NewDecoder(resp.Body).Decode(&c); err != nil {
		t.Fatal(err)
	}
	return c
}

func postJSON(t *testing.T, url string, body any) *http.Response {
	t.Helper()
	b, _ := json.Marshal(body)
	resp, err := http.Post(url, "application/json", strings.NewReader(string(b)))
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func getJSON[T any](t *testing.T, url string) T {
	t.Helper()
	resp, err := http.Get(url)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET %s: %s", url, resp.Status)
	}
	var out T
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

type sseEvt struct {
	Event string
	Data  string
}

func readSSE(t *testing.T, resp *http.Response) []sseEvt {
	t.Helper()
	defer resp.Body.Close()
	var events []sseEvt
	scanner := bufio.NewScanner(resp.Body)
	var cur sseEvt
	hasData := false
	for scanner.Scan() {
		line := scanner.Text()
		switch {
		case strings.HasPrefix(line, "event: "):
			cur.Event = strings.TrimPrefix(line, "event: ")
		case strings.HasPrefix(line, "data: "):
			cur.Data = strings.TrimPrefix(line, "data: ")
			hasData = true
		case line == "" && hasData:
			events = append(events, cur)
			cur = sseEvt{}
			hasData = false
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatalf("SSE lesen: %v", err)
	}
	return events
}

func doneContent(t *testing.T, events []sseEvt) (messageID, content string) {
	t.Helper()
	if len(events) == 0 || events[len(events)-1].Event != "done" {
		t.Fatalf("letztes Event ist nicht done: %+v", events)
	}
	var d struct {
		MessageID string `json:"messageId"`
		Content   string `json:"content"`
	}
	if err := json.Unmarshal([]byte(events[len(events)-1].Data), &d); err != nil {
		t.Fatal(err)
	}
	return d.MessageID, d.Content
}

func TestProvidersListsModels(t *testing.T) {
	srv := newTestServer(t, &mockProvider{})

	var infos []providerInfo
	resp, err := http.Get(srv.URL + "/api/providers")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&infos); err != nil {
		t.Fatal(err)
	}
	if len(infos) != 1 || infos[0].ID != "mock" {
		t.Fatalf("unerwartete Provider: %+v", infos)
	}
	if len(infos[0].Models) != 2 || infos[0].Models[0] != "test-model" {
		t.Fatalf("unerwartete Modelle: %+v", infos[0].Models)
	}
}

func TestSendStreamsAndPersists(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Hallo", ", ", "Welt!"}}
	srv := newTestServer(t, mp)
	c := newChat(t, srv.URL)

	resp := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{"content": "Hi"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status %s", resp.Status)
	}
	events := readSSE(t, resp)

	var deltas []string
	for _, e := range events {
		if e.Event != "delta" {
			continue
		}
		var d struct {
			Content string `json:"content"`
		}
		json.Unmarshal([]byte(e.Data), &d)
		deltas = append(deltas, d.Content)
	}
	if got := strings.Join(deltas, ""); got != "Hallo, Welt!" {
		t.Fatalf("falsche Deltas: %q", got)
	}
	if _, content := doneContent(t, events); content != "Hallo, Welt!" {
		t.Fatalf("falscher done-Content: %q", content)
	}

	detail := getJSON[chatDetail](t, srv.URL+"/api/chats/"+c.ID)
	if len(detail.Messages) != 2 {
		t.Fatalf("erwartet 2 Nachrichten, bekommen %d", len(detail.Messages))
	}
	if detail.Messages[0].Role != "user" || detail.Messages[0].Content != "Hi" {
		t.Fatalf("user message falsch: %+v", detail.Messages[0])
	}
	if detail.Messages[1].Role != "assistant" || detail.Messages[1].Content != "Hallo, Welt!" {
		t.Fatalf("assistant message falsch: %+v", detail.Messages[1])
	}
	if detail.Chat.Title == "Neuer Chat" {
		t.Fatal("Titel wurde nicht gesetzt")
	}

	req := mp.lastRequest(t)
	if !req.Stream || req.Model != "test-model" {
		t.Fatalf("unerwarteter Request: %+v", req)
	}
	if len(req.Messages) != 1 || req.Messages[0].Role != "user" || req.Messages[0].Content != "Hi" {
		t.Fatalf("unerwarteter Nachrichtenverlauf: %+v", req.Messages)
	}
}

func TestSystemPromptIsSent(t *testing.T) {
	mp := &mockProvider{chunks: []string{"ok"}}
	srv := newTestServer(t, mp)

	resp := postJSON(t, srv.URL+"/api/chats", map[string]any{
		"model": "test-model", "providerId": "mock", "systemPrompt": "Du bist ein Pilot.",
	})
	defer resp.Body.Close()
	var c store.Chat
	json.NewDecoder(resp.Body).Decode(&c)

	resp2 := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{"content": "Hi"})
	readSSE(t, resp2)

	req := mp.lastRequest(t)
	if len(req.Messages) == 0 || req.Messages[0].Role != "system" || req.Messages[0].Content != "Du bist ein Pilot." {
		t.Fatalf("System-Prompt fehlt oder falsch: %+v", req.Messages)
	}
}

func TestPrefillAppendsAssistantTurn(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Fortsetzung"}}
	srv := newTestServer(t, mp)
	c := newChat(t, srv.URL)

	resp := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{
		"content": "Frage",
		"prefill": "Antwort:",
	})
	events := readSSE(t, resp)
	if _, content := doneContent(t, events); content != "Antwort:Fortsetzung" {
		t.Fatalf("Prefill+Stream falsch: %q", content)
	}

	req := mp.lastRequest(t)
	last := req.Messages[len(req.Messages)-1]
	if last.Role != "assistant" || last.Content != "Antwort:" {
		t.Fatalf("Prefill nicht als letzter assistant-Turn angehängt: %+v", req.Messages)
	}
}

func TestRegenerateCreatesVariant(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Version 1"}}
	srv := newTestServer(t, mp)
	c := newChat(t, srv.URL)

	resp := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{"content": "Frage"})
	firstID, _ := doneContent(t, readSSE(t, resp))

	mp.chunks = []string{"Version 2"}
	resp2 := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{"messageId": firstID})
	if _, content := doneContent(t, readSSE(t, resp2)); content != "Version 2" {
		t.Fatalf("falscher Regenerate-Content: %q", content)
	}

	detail := getJSON[chatDetail](t, srv.URL+"/api/chats/"+c.ID)
	if len(detail.Messages) != 2 {
		t.Fatalf("aktiver Pfad sollte 2 Nachrichten haben, bekommen %d", len(detail.Messages))
	}
	if detail.Messages[1].Content != "Version 2" {
		t.Fatalf("falsche aktive Variante: %q", detail.Messages[1].Content)
	}

	vars := getJSON[[]store.Message](t, srv.URL+"/api/chats/"+c.ID+"/messages/"+firstID+"/variants")
	if len(vars) != 2 {
		t.Fatalf("erwartet 2 Varianten, bekommen %d", len(vars))
	}

	actResp, err := http.Post(srv.URL+"/api/chats/"+c.ID+"/messages/"+firstID+"/activate", "application/json", strings.NewReader(""))
	if err != nil {
		t.Fatal(err)
	}
	defer actResp.Body.Close()
	detail2 := getJSON[chatDetail](t, srv.URL+"/api/chats/"+c.ID)
	if len(detail2.Messages) != 2 || detail2.Messages[1].Content != "Version 1" {
		t.Fatalf("Variante 1 nicht wiederhergestellt: %+v", detail2.Messages)
	}
}

func TestEditUserMessageBranches(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Alt"}}
	srv := newTestServer(t, mp)
	c := newChat(t, srv.URL)

	resp := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{"content": "Original"})
	readSSE(t, resp)

	detail := getJSON[chatDetail](t, srv.URL+"/api/chats/"+c.ID)
	userFirstID := detail.Messages[0].ID

	mp.chunks = []string{"Neu"}
	resp2 := postJSON(t, srv.URL+"/api/chats/"+c.ID+"/completions", map[string]any{
		"messageId": userFirstID,
		"content":   "Editiert",
	})
	events2 := readSSE(t, resp2)
	if events2[len(events2)-1].Event != "done" {
		t.Fatalf("edit-Flow fehlgeschlagen: %+v", events2)
	}

	detail2 := getJSON[chatDetail](t, srv.URL+"/api/chats/"+c.ID)
	if len(detail2.Messages) != 2 {
		t.Fatalf("erwartet 2 aktive Nachrichten, bekommen %d", len(detail2.Messages))
	}
	if detail2.Messages[0].Content != "Editiert" || detail2.Messages[1].Content != "Neu" {
		t.Fatalf("falscher aktiver Zweig: %+v", detail2.Messages)
	}

	vars := getJSON[[]store.Message](t, srv.URL+"/api/chats/"+c.ID+"/messages/"+userFirstID+"/variants")
	if len(vars) != 2 {
		t.Fatalf("erwartet 2 User-Varianten, bekommen %d", len(vars))
	}
}
