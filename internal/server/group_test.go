package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestGroupModelPermissions(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	createUser := func(name, email string) string {
		t.Helper()
		body, _ := json.Marshal(map[string]string{
			"name": name, "email": email, "password": "geheim123", "role": "user",
		})
		resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/users", cookie, string(body))
		var u struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusCreated || u.ID == "" {
			t.Fatalf("nutzer anlegen: %s", resp.Status)
		}
		return u.ID
	}
	maxID := createUser("Max", "max@x.de")
	createUser("Ohne", "ohne@x.de")
	maxCookie := login(t, srv.URL, "max@x.de", "geheim123")
	ohneCookie := login(t, srv.URL, "ohne@x.de", "geheim123")

	// Gruppe anlegen, nur test-model freischalten, Max Mitglied.
	body, _ := json.Marshal(map[string]string{"name": "Team"})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/groups", cookie, string(body))
	var grp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&grp); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || grp.ID == "" {
		t.Fatalf("gruppe anlegen: %s", resp.Status)
	}
	body, _ = json.Marshal(map[string]any{
		"members": []string{maxID},
		"models":  []string{"test-model"},
	})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/groups/"+grp.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gruppe aktualisieren: %s", resp.Status)
	}

	// Modelllisten: Max nur test-model, Admin und Nutzer ohne Gruppe alles.
	allowed := func(c string) []string {
		t.Helper()
		resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/providers", c, "")
		var infos []providerInfo
		if err := json.NewDecoder(resp.Body).Decode(&infos); err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK || len(infos) != 1 {
			t.Fatalf("provider: %s", resp.Status)
		}
		return infos[0].Models
	}
	if got := allowed(maxCookie); len(got) != 1 || got[0] != "test-model" {
		t.Fatalf("max sollte nur test-model sehen: %+v", got)
	}
	if got := allowed(ohneCookie); len(got) != 2 {
		t.Fatalf("nutzer ohne gruppe sollte alles sehen: %+v", got)
	}
	if got := allowed(cookie); len(got) != 2 {
		t.Fatalf("admin sollte alles sehen: %+v", got)
	}

	// Completions: unzulässiges Modell => 403, zulässiges => 200.
	completion := func(c, model string) int {
		t.Helper()
		body, _ := json.Marshal(map[string]any{"model": model})
		resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats", c, string(body))
		var chat struct {
			ID string `json:"id"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		body, _ = json.Marshal(map[string]string{"content": "Hi"})
		resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats/"+chat.ID+"/completions", c, string(body))
		resp.Body.Close()
		return resp.StatusCode
	}
	if code := completion(maxCookie, "other-model"); code != http.StatusForbidden {
		t.Fatalf("gesperrtes Modell akzeptiert: %s", http.StatusText(code))
	}
	if code := completion(maxCookie, "test-model"); code != http.StatusOK {
		t.Fatalf("freigeschaltetes Modell abgelehnt: %s", http.StatusText(code))
	}

	// Wildcard-Muster: other-* schaltet other-model frei, test-model nicht.
	body, _ = json.Marshal(map[string]any{"models": []string{"other-*"}})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/groups/"+grp.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gruppe aktualisieren: %s", resp.Status)
	}
	if got := allowed(maxCookie); len(got) != 1 || got[0] != "other-model" {
		t.Fatalf("wildcard-Freischaltung falsch: %+v", got)
	}
}
