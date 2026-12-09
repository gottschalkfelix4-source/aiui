package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestRegisterSelfSignup(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})

	// Registrierung ist standardmäßig erlaubt; neues Konto hat Rolle "user".
	resp := postJSON(t, srv.URL+"/api/register", map[string]any{
		"name": "Neu", "email": "neu@lokal", "password": "neu12345",
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("registrierung: %s", resp.Status)
	}
	// Direkt angemeldet und mit dem neuen Konto login-fähig.
	var session string
	for _, c := range resp.Cookies() {
		if c.Name == "aiui_session" {
			session = c.Name + "=" + c.Value
		}
	}
	if session == "" {
		t.Fatal("registrierung lieferte kein Session-Cookie")
	}
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/chats", session, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("registriertes Konto ohne Session nutzbar: %s", resp.Status)
	}
	login(t, srv.URL, "neu@lokal", "neu12345")

	// Zu kurzes Passwort und doppelte E-Mail werden abgelehnt.
	resp = postJSON(t, srv.URL+"/api/register", map[string]any{
		"name": "Kurz", "email": "kurz@lokal", "password": "123",
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("zu kurzes Passwort akzeptiert: %s", resp.Status)
	}
	resp = postJSON(t, srv.URL+"/api/register", map[string]any{
		"name": "Nochmal", "email": "neu@lokal", "password": "neu12345",
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("doppelte E-Mail akzeptiert: %s", resp.Status)
	}

	// Admin deaktiviert die Registrierung -> 403.
	cookie := login(t, srv.URL, "admin", "geheim123")
	body, _ := json.Marshal(map[string]string{"signupEnabled": "false"})
	resp = reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("einstellung speichern: %s", resp.Status)
	}
	resp = postJSON(t, srv.URL+"/api/register", map[string]any{
		"name": "Später", "email": "spaeter@lokal", "password": "spaeter123",
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("registrierung trotz Deaktivierung erlaubt: %s", resp.Status)
	}

	// /api/config spiegelt den Zustand.
	resp, err := http.Get(srv.URL + "/api/config")
	if err != nil {
		t.Fatal(err)
	}
	var cfg struct {
		Signup bool `json:"signup"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if cfg.Signup {
		t.Fatal("config meldet signup trotz Deaktivierung")
	}
}

func TestRegisterForbiddenInOpenMode(t *testing.T) {
	srv := newTestServer(t, &mockProvider{})
	resp := postJSON(t, srv.URL+"/api/register", map[string]any{
		"name": "Offen", "email": "offen@lokal", "password": "offen123",
	})
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("registrierung im offenen Modus: %s", resp.Status)
	}
}
