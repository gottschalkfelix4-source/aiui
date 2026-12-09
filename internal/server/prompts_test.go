package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aiui/aiui/internal/store"
)

func TestPromptsCRUDAndGlobal(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Globalen Prompt als Admin anlegen
	b, _ := json.Marshal(map[string]any{"title": "Zusammenfassen", "content": "Fasse zusammen: ", "global": true})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/prompts", cookie, string(b))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("globalen Prompt anlegen: %s", resp.Status)
	}
	var global store.Prompt
	if err := json.NewDecoder(resp.Body).Decode(&global); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !global.Global {
		t.Fatal("globaler Prompt als nicht-global markiert")
	}

	// Normalen User anlegen
	b, _ = json.Marshal(map[string]any{"name": "Mia", "email": "mia@lokal", "password": "mia12345", "role": "user"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/users", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("user anlegen: %s", resp.Status)
	}
	userCookie := login(t, srv.URL, "mia@lokal", "mia12345")

	// User sieht nur den globalen Prompt
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/prompts", userCookie, "")
	var list []store.Prompt
	if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(list) != 1 || !list[0].Global {
		t.Fatalf("user sieht %+v", list)
	}

	// User kann globalen Prompt weder ändern noch löschen
	b, _ = json.Marshal(map[string]any{"title": "Gehackt"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/prompts/"+global.ID, userCookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("user editiert globalen Prompt: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/prompts/"+global.ID, userCookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("user löscht globalen Prompt: %s", resp.Status)
	}

	// User legt eigenen Prompt an und löscht ihn wieder
	b, _ = json.Marshal(map[string]any{"title": "Meins", "content": "Inhalt"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/prompts", userCookie, string(b))
	var own store.Prompt
	if err := json.NewDecoder(resp.Body).Decode(&own); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || own.Global {
		t.Fatalf("eigener Prompt: %s / %+v", resp.Status, own)
	}
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/prompts/"+own.ID, userCookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("eigener Prompt löschen: %s", resp.Status)
	}

	// Admin darf globalen Prompt ändern
	b, _ = json.Marshal(map[string]any{"description": "kurz"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/prompts/"+global.ID, cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin editiert globalen Prompt: %s", resp.Status)
	}
}
