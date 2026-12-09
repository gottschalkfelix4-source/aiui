package server

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

// Temporäre Chats streamen ohne Persistenz: nach der Completion darf
// kein Chat und keine Nachricht in der Datenbank liegen.
func TestTempCompletionsEphemeral(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Hallo ", "zurück"}}
	srv := newTestServer(t, mp)

	body, _ := json.Marshal(map[string]any{
		"messages": []map[string]string{{"role": "user", "content": "Hallo temporär"}},
		"model":    "mock-model",
	})
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/temp-completions", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("temp-completions: %s", resp.Status)
	}
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := string(raw)
	if !strings.Contains(out, "event: delta") || !strings.Contains(out, "event: done") {
		t.Fatalf("SSE-Stream erwartet, bekommen: %s", out)
	}

	// Nichts persistiert.
	resp, err = http.Get(srv.URL + "/api/chats")
	if err != nil {
		t.Fatal(err)
	}
	var chats []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&chats); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(chats) != 0 {
		t.Fatalf("temporäre Chat-Historie persistiert: %+v", chats)
	}

	// Leere Anfrage wird abgelehnt.
	body, _ = json.Marshal(map[string]any{"messages": []map[string]string{}})
	req, _ = http.NewRequest(http.MethodPost, srv.URL+"/api/temp-completions", strings.NewReader(string(body)))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("leere Anfrage akzeptiert: %s", resp.Status)
	}
}
