package server

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/aiui/aiui/internal/store"
)

func TestAccountSelfService(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Eigenes Konto lesen
	resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/account", cookie, "")
	var me store.User
	if err := json.NewDecoder(resp.Body).Decode(&me); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || me.Role != "admin" {
		t.Fatalf("konto lesen: %s / %+v", resp.Status, me)
	}

	// Name und E-Mail ändern
	b, _ := json.Marshal(map[string]any{"name": "Admin Umbenannt", "email": "admin@lokal"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/account", cookie, string(b))
	var updated store.User
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || updated.Name != "Admin Umbenannt" || updated.Email != "admin@lokal" {
		t.Fatalf("konto ändern: %s / %+v", resp.Status, updated)
	}

	// Passwort nur mit korrektem aktuellem Passwort ändern
	b, _ = json.Marshal(map[string]any{"currentPassword": "falsch", "newPassword": "neu123456"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/account", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("falsches aktuelles Passwort akzeptiert: %s", resp.Status)
	}
	b, _ = json.Marshal(map[string]any{"currentPassword": "geheim123", "newPassword": "neu123456"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/account", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("passwort ändern: %s", resp.Status)
	}

	// Login mit neuem Passwort (per E-Mail) funktioniert
	newCookie := login(t, srv.URL, "admin@lokal", "neu123456")
	if newCookie == "" {
		t.Fatal("login mit neuem Passwort fehlgeschlagen")
	}

	// Zu kurzes neues Passwort wird abgelehnt
	b, _ = json.Marshal(map[string]any{"currentPassword": "neu123456", "newPassword": "kurz"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/account", newCookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("zu kurzes Passwort akzeptiert: %s", resp.Status)
	}
}
