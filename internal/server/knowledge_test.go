package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"testing"
)

func TestKnowledgeUploadAndRAG(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Wissensbasis anlegen.
	body, _ := json.Marshal(map[string]string{"name": "Wiki"})
	resp := reqWithCookie(t, http.MethodPost, srv.URL+"/api/knowledge", cookie, string(body))
	var kb struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&kb); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated || kb.ID == "" {
		t.Fatalf("wissensbasis anlegen: %s", resp.Status)
	}

	// Ohne Embedding-Modell wird der Upload abgelehnt; danach Modell setzen
	// und erneut hochladen. Der Multipart-Body wird bewusst frisch gebaut.
	upload := func() *http.Response {
		var buf bytes.Buffer
		mw := multipart.NewWriter(&buf)
		fw, err := mw.CreateFormFile("file", "wiki.txt")
		if err != nil {
			t.Fatal(err)
		}
		_, _ = fw.Write([]byte("Die Katze schläft auf der warmen Matte am Fenster.\n\nDer Hund läuft gern im Park."))
		mw.Close()
		req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/knowledge/"+kb.ID+"/files", &buf)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Content-Type", mw.FormDataContentType())
		req.Header.Set("Cookie", cookie)
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	resp = upload()
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("upload ohne Embedding-Modell akzeptiert: %s", resp.Status)
	}

	// Embedding-Modell setzen und Datei hochladen.
	body, _ = json.Marshal(map[string]string{"embeddingModel": "test-embed"})
	resp = reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("einstellung speichern: %s", resp.Status)
	}
	resp = upload()
	var file struct {
		ID         string `json:"id"`
		ChunkCount int    `json:"chunkCount"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&file); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	// Kurze Absätze werden zu einem Chunk zusammengefasst; entscheidend ist,
	// dass die Datei als Chunk vorliegt (die RAG-Prüfung folgt).
	if resp.StatusCode != http.StatusCreated || file.ChunkCount < 1 {
		t.Fatalf("upload: %s / %+v", resp.Status, file)
	}

	// Chat anlegen, Wissensbasis anhängen, fragen.
	body, _ = json.Marshal(map[string]any{"model": "test-model"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats", cookie, string(body))
	var chat struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&chat); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	body, _ = json.Marshal(map[string]any{"knowledgeIds": []string{kb.ID}})
	resp = reqWithCookie(t, http.MethodPatch, srv.URL+"/api/chats/"+chat.ID, cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("wissensbasis anhängen: %s", resp.Status)
	}

	body, _ = json.Marshal(map[string]string{"content": "Was schläft auf der Matte?"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/chats/"+chat.ID+"/completions", cookie, string(body))
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("completion: %s / %s", resp.Status, raw)
	}

	// Der Provider muss den abgerufenen Chunk als System-Kontext bekommen haben.
	last := mp.lastRequest(t)
	found := false
	for _, m := range last.Messages {
		if m.Role == "system" && strings.Contains(m.Content, "Katze schläft") {
			found = true
		}
	}
	if !found {
		t.Fatalf("RAG-Kontext fehlt in den Provider-Nachrichten: %+v", last.Messages)
	}
}
