package server

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestCustomModels(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/providers", cookie, "")
	var providers []struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&providers); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(providers) != 1 {
		t.Fatalf("provider: %s", resp.Status)
	}
	providerID := providers[0].ID

	// Validierung: fehlende Felder und fremder Anbieter werden abgelehnt.
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/models", cookie, `{"modelId":"x"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("leere Anfrage akzeptiert: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/models", cookie, `{"providerId":"fremd","modelId":"x"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("fremder Anbieter akzeptiert: %s", resp.Status)
	}

	// Eigenes Modell anlegen (der Provider listet die ID nicht).
	body, _ := json.Marshal(map[string]string{
		"providerId": providerID, "modelId": "eigen-gpt", "name": "Eigenes GPT",
	})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/models", cookie, string(body))
	var cm struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cm); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || cm.ID == "" {
		t.Fatalf("eigenes Modell anlegen: %s", resp.Status)
	}

	// Modelliste: eigenes Modell mit Anzeigename in custom, ID nicht in models.
	providerModels := func(c string) providerInfo {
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
		return infos[0]
	}
	info := providerModels(cookie)
	if len(info.Custom) != 1 || info.Custom[0].ModelID != "eigen-gpt" || info.Custom[0].Name != "Eigenes GPT" {
		t.Fatalf("eigenes Modell fehlt oder ist falsch: %+v", info.Custom)
	}
	for _, m := range info.Models {
		if m == "eigen-gpt" {
			t.Fatalf("eigene ID darf nicht zusätzlich in models stehen: %+v", info.Models)
		}
	}

	// Completion mit eigener Modell-ID wird durchgereicht.
	body, _ = json.Marshal(map[string]any{"model": "eigen-gpt"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats", cookie, string(body))
	var chat struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	body, _ = json.Marshal(map[string]string{"content": "Hi"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats/"+chat.ID+"/completions", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("completion mit eigenem Modell: %s", resp.Status)
	}
	if got := mp.lastRequest(t).Model; got != "eigen-gpt" {
		t.Fatalf("provider sollte eigen-gpt sehen: %q", got)
	}

	// Umbenennen wirkt sich auf die Modelliste aus.
	body, _ = json.Marshal(map[string]string{"name": "Umbenannt"})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/models/"+cm.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("umbenennen: %s", resp.Status)
	}
	if info := providerModels(cookie); len(info.Custom) != 1 || info.Custom[0].Name != "Umbenannt" {
		t.Fatalf("umbenannter Name fehlt: %+v", info.Custom)
	}

	// Löschen.
	resp = reqWithCookie(t, http.MethodDelete, srv.URL+"/api/admin/models/"+cm.ID, cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("löschen: %s", resp.Status)
	}
	if info := providerModels(cookie); len(info.Custom) != 0 {
		t.Fatalf("gelöschtes Modell noch sichtbar: %+v", info.Custom)
	}
}

// TestCustomModelsRespectGroups prüft, dass eigene Modelle den
// Gruppen-Freischalten unterliegen wie die gelisteten Modelle.
func TestCustomModelsRespectGroups(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/admin/providers", cookie, "")
	var providers []struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&providers); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK || len(providers) != 1 {
		t.Fatalf("provider: %s", resp.Status)
	}
	providerID := providers[0].ID

	body, _ := json.Marshal(map[string]string{
		"name": "Max", "email": "max@x.de", "password": "geheim123", "role": "user",
	})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/users", cookie, string(body))
	var u struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&u); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	maxCookie := login(t, srv.URL, "max@x.de", "geheim123")

	body, _ = json.Marshal(map[string]string{"name": "Team"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/groups", cookie, string(body))
	var grp struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&grp); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	body, _ = json.Marshal(map[string]any{
		"members": []string{u.ID},
		"models":  []string{"test-model"},
	})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/admin/groups/"+grp.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("gruppe aktualisieren: %s", resp.Status)
	}

	body, _ = json.Marshal(map[string]string{
		"providerId": providerID, "modelId": "eigen-gpt", "name": "Eigenes GPT",
	})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/admin/models", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("eigenes Modell anlegen: %s", resp.Status)
	}

	// Max (Gruppe erlaubt nur test-model) sieht das eigene Modell nicht.
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/providers", maxCookie, "")
	var infos []providerInfo
	if err := json.NewDecoder(resp.Body).Decode(&infos); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if len(infos[0].Custom) != 0 {
		t.Fatalf("gesperrtes eigenes Modell sichtbar: %+v", infos[0].Custom)
	}

	// Completion mit gesperrter eigener Modell-ID => 403.
	body, _ = json.Marshal(map[string]any{"model": "eigen-gpt"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats", maxCookie, string(body))
	var chat struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	body, _ = json.Marshal(map[string]string{"content": "Hi"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats/"+chat.ID+"/completions", maxCookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("gesperrtes eigenes Modell akzeptiert: %s", resp.Status)
	}
}
