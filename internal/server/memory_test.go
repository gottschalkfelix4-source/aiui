package server

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestMemoryCRUDAndInjection(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Leeren Eintrag ablehnen.
	body, _ := json.Marshal(map[string]string{"content": "  "})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/memories", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("leerer Eintrag akzeptiert: %s", resp.Status)
	}

	// Eintrag anlegen.
	body, _ = json.Marshal(map[string]string{"content": "Der Nutzer heißt Felix und fährt Unraid."})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/memories", cookie, string(body))
	var mem struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&mem); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || mem.ID == "" {
		t.Fatalf("memory anlegen: %s / %+v", resp.Status, mem)
	}

	// Bearbeiten.
	body, _ = json.Marshal(map[string]string{"content": "Der Nutzer heißt Felix und hostet auf Unraid."})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/memories/"+mem.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("memory bearbeiten: %s", resp.Status)
	}

	// Chat anlegen und fragen — der Provider muss die Memory als
	// System-Kontext bekommen haben.
	body, _ = json.Marshal(map[string]any{"model": "test-model"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats", cookie, string(body))
	var chat struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	body, _ = json.Marshal(map[string]string{"content": "Wer bin ich?"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats/"+chat.ID+"/completions", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("completion: %s", resp.Status)
	}
	last := mp.lastRequest(t)
	found := false
	for _, m := range last.Messages {
		if m.Role == "system" && strings.Contains(m.Content, "Felix") {
			found = true
		}
	}
	if !found {
		t.Fatalf("Memory-Kontext fehlt in den Provider-Nachrichten: %+v", last.Messages)
	}

	// Löschen — danach ist die Liste wieder leer.
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/memories/"+mem.ID, cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("memory löschen: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/memories", cookie, "")
	var mems []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&mems); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(mems) != 0 {
		t.Fatalf("liste nach Löschung nicht leer: %+v", mems)
	}
}

func TestMemoryInOpenMode(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := newTestServer(t, mp)

	// Im offenen Modus gehören Memories dem synthesisierten Nutzer "local".
	body, _ := json.Marshal(map[string]string{"content": "Lokale Notiz"})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/memories", "", string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("memory im offenen Modus: %s", resp.Status)
	}

	body, _ = json.Marshal(map[string]any{"model": "test-model"})
	resp, err := http.Post(srv.URL+"/api/chats", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	var chat struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	body, _ = json.Marshal(map[string]string{"content": "Hallo"})
	resp, err = http.Post(srv.URL+"/api/chats/"+chat.ID+"/completions", "application/json", strings.NewReader(string(body)))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("completion: %s", resp.Status)
	}
	last := mp.lastRequest(t)
	found := false
	for _, m := range last.Messages {
		if m.Role == "system" && strings.Contains(m.Content, "Lokale Notiz") {
			found = true
		}
	}
	if !found {
		t.Fatalf("Memory-Kontext fehlt im offenen Modus: %+v", last.Messages)
	}
}
