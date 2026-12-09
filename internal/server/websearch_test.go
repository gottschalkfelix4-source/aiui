package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

func TestWebSearchInjection(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := newTestServer(t, mp)

	var mu sync.Mutex
	var lastQuery string
	searx := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		lastQuery = r.URL.Query().Get("q")
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"results":[{"title":"SearxNG Treffer","url":"https://example.org/a","content":"Inhalt des Treffers"}]}`)
	}))
	defer searx.Close()

	// SearxNG-URL als Einstellung setzen (offener Modus: Admin-Routen offen).
	body, _ := json.Marshal(map[string]string{"webSearchUrl": searx.URL})
	resp := reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", "", string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("einstellung speichern: %s", resp.Status)
	}

	hasWebResults := func() bool {
		last := mp.lastRequest(t)
		for _, m := range last.Messages {
			if m.Role == "system" && strings.Contains(m.Content, "Web-Suchergebnisse") {
				return true
			}
		}
		return false
	}

	// Chat ohne Websuche: keine Injection.
	c1 := newChat(t, srv.URL)
	resp = postJSON(t, srv.URL+"/api/chats/"+c1.ID+"/completions", map[string]any{"content": "Frage ohne Suche"})
	readSSE(t, resp)
	if hasWebResults() {
		t.Fatal("Websuche ohne Toggle injiziert Kontext")
	}

	// Chat mit Websuche: Top-Treffer als System-Kontext, Frage als Query.
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/chats/"+c1.ID, "", `{"webSearch":true}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("chat patchen: %s", resp.Status)
	}
	resp = postJSON(t, srv.URL+"/api/chats/"+c1.ID+"/completions", map[string]any{"content": "Wie ist das Wetter?"})
	readSSE(t, resp)
	if !hasWebResults() {
		t.Fatal("Websuche-Kontext fehlt in den Provider-Nachrichten")
	}
	mu.Lock()
	q := lastQuery
	mu.Unlock()
	if q != "Wie ist das Wetter?" {
		t.Fatalf("falsche Suchanfrage: %q", q)
	}
	last := mp.lastRequest(t)
	found := false
	for _, m := range last.Messages {
		if m.Role == "system" && strings.Contains(m.Content, "SearxNG Treffer") && strings.Contains(m.Content, "example.org/a") {
			found = true
		}
	}
	if !found {
		t.Fatalf("Treffer fehlen im Kontext: %+v", last.Messages)
	}
}
