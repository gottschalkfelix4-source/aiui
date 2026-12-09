package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/aiui/aiui/internal/config"
	"github.com/aiui/aiui/internal/store"
)

// authTestServer baut eine Instanz mit Passwort-Auth; der Bootstrap-Admin
// stammt aus AIUI_PASSWORD (hier "geheim123").
func authTestServer(t *testing.T, mp *mockProvider) *httptest.Server {
	t.Helper()
	ts := httptest.NewServer(mp.handler())
	t.Cleanup(ts.Close)

	st, err := store.Open(t.TempDir())
	if err != nil {
		t.Fatalf("store: %v", err)
	}
	t.Cleanup(func() { st.Close() })

	cfg := config.Config{
		Password: "geheim123",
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

// login meldet an und liefert das Session-Cookie als Header-Wert.
func login(t *testing.T, url, username, password string) string {
	t.Helper()
	resp := postJSON(t, url+"/api/login", map[string]any{"username": username, "password": password})
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login %q: %s", username, resp.Status)
	}
	for _, c := range resp.Cookies() {
		if c.Name == "aiui_session" {
			return c.Name + "=" + c.Value
		}
	}
	t.Fatal("login lieferte kein Session-Cookie")
	return ""
}

func reqWithCookie(t *testing.T, method, url, cookie, body string) *http.Response {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Cookie", cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func TestLoginRequiredAndBootstrapAdmin(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})

	// Ohne Session greift nichts.
	resp, err := http.Get(srv.URL + "/api/providers")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("ohne Session: erwartet 401, bekommen %s", resp.Status)
	}

	// Falsches Passwort.
	resp = postJSON(t, srv.URL+"/api/login", map[string]any{"username": "admin", "password": "falsch"})
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("falsches Passwort: erwartet 401, bekommen %s", resp.Status)
	}

	// Bootstrap-Admin aus AIUI_PASSWORD kann sich anmelden.
	cookie := login(t, srv.URL, "admin", "geheim123")
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/providers", cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mit Session: erwartet 200, bekommen %s", resp.Status)
	}

	// Logout macht die Session unbrauchbar.
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/logout", cookie, "")
	resp.Body.Close()
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/chats", cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("nach Logout: erwartet 401, bekommen %s", resp.Status)
	}
}

func TestAdminUsersCRUDAndRoles(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})
	cookie := login(t, srv.URL, "admin", "geheim123")

	// User anlegen
	b, _ := json.Marshal(map[string]any{"name": "Mia", "email": "mia@lokal", "password": "mia12345", "role": "user"})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/users", cookie, string(b))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("user anlegen: %s", resp.Status)
	}
	var created store.User
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	// Doppelte E-Mail wird abgewiesen
	b, _ = json.Marshal(map[string]any{"name": "Mia 2", "email": "mia@lokal", "password": "mia12345"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/users", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("doppelte E-Mail: erwartet 400, bekommen %s", resp.Status)
	}

	// Nicht-Admin: Admin-Bereich verweigert, Chats laufen trotzdem
	userCookie := login(t, srv.URL, "mia@lokal", "mia12345")
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/users", userCookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("user im Admin-Bereich: erwartet 403, bekommen %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/chats", userCookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("chats für user: erwartet 200, bekommen %s", resp.Status)
	}

	// Admin-ID ermitteln
	var users []store.User
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/users", cookie, "")
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(users) != 2 {
		t.Fatalf("erwartet 2 User, bekommen %d", len(users))
	}
	var adminID string
	for _, u := range users {
		if u.Role == "admin" {
			adminID = u.ID
		}
	}

	// Letzter Admin: weder Selbst-Löschung noch Rollen-Entzug
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/admin/users/"+adminID, cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Selbst-Löschung des letzten Admins: erwartet 400, bekommen %s", resp.Status)
	}
	b, _ = json.Marshal(map[string]any{"role": "user"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/users/"+adminID, cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("Rollen-Entzug des letzten Admins: erwartet 400, bekommen %s", resp.Status)
	}

	// Normalen User löschen
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/admin/users/"+created.ID, cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("user löschen: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/users", cookie, "")
	if err := json.NewDecoder(resp.Body).Decode(&users); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(users) != 1 {
		t.Fatalf("erwartet 1 User nach Löschung, bekommen %d", len(users))
	}
}

func TestAdminProvidersCRUD(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Aus der Env-Konfiguration geseeded
	var seeded []store.ProviderRow
	resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/providers", cookie, "")
	if err := json.NewDecoder(resp.Body).Decode(&seeded); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(seeded) != 1 || seeded[0].ID != "mock" {
		t.Fatalf("erwartet 1 geseehten Provider, bekommen %+v", seeded)
	}

	// Anlegen
	b, _ := json.Marshal(map[string]any{"name": "Zwei", "baseUrl": "http://127.0.0.1:9/v1"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/providers", cookie, string(b))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("provider anlegen: %s", resp.Status)
	}
	var created store.ProviderRow
	if err := json.NewDecoder(resp.Body).Decode(&created); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	// Testet den (nicht erreichbaren) Anbieter -> Fehler im Response-Body
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/providers/"+created.ID+"/test", cookie, "")
	var testRes struct {
		Models []string `json:"models"`
		Error  string   `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&testRes); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if testRes.Error == "" {
		t.Fatal("erwartet Fehler beim Test des unerreichbaren Anbieters")
	}

	// Ändern und löschen
	b, _ = json.Marshal(map[string]any{"name": "Zwei benannt"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/providers/"+created.ID, cookie, string(b))
	var updated store.ProviderRow
	if err := json.NewDecoder(resp.Body).Decode(&updated); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if updated.Name != "Zwei benannt" {
		t.Fatalf("umbenennen fehlgeschlagen: %+v", updated)
	}

	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/admin/providers/"+created.ID, cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("provider löschen: %s", resp.Status)
	}
}

func TestAdminSettings(t *testing.T) {
	srv := authTestServer(t, &mockProvider{})
	cookie := login(t, srv.URL, "admin", "geheim123")

	b, _ := json.Marshal(map[string]any{"name": "Mein Aiui", "defaultTheme": "light"})
	resp := reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("settings speichern: %s", resp.Status)
	}

	cfgResp, err := http.Get(srv.URL + "/api/config")
	if err != nil {
		t.Fatal(err)
	}
	defer cfgResp.Body.Close()
	var cfg struct {
		Name         string `json:"name"`
		DefaultTheme string `json:"defaultTheme"`
	}
	if err := json.NewDecoder(cfgResp.Body).Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.Name != "Mein Aiui" || cfg.DefaultTheme != "light" {
		t.Fatalf("config spiegelt settings nicht: %+v", cfg)
	}

	// Ungültige Werte werden abgewiesen
	b, _ = json.Marshal(map[string]any{"defaultTheme": "blue"})
	resp = reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("ungültiges Theme: erwartet 400, bekommen %s", resp.Status)
	}
	b, _ = json.Marshal(map[string]any{"irgendwas": "x"})
	resp = reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(b))
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("unbekannte Einstellung: erwartet 400, bekommen %s", resp.Status)
	}
}
