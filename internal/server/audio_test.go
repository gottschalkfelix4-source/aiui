package server

import (
	"bytes"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"testing"
)

func TestAudioTTSAndSTT(t *testing.T) {
	mp := &mockProvider{chunks: []string{"Okay"}}
	srv := authTestServer(t, mp)
	cookie := login(t, srv.URL, "admin", "geheim123")

	// Ohne Konfiguration: Features deaktiviert (Config-Flags + 400).
	resp := reqWithCookie(t, http.MethodGet, srv.URL+"/api/config", cookie, "")
	var cfg struct {
		TTS bool `json:"tts"`
		STT bool `json:"stt"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if cfg.TTS || cfg.STT {
		t.Fatalf("audio-features sollten deaktiviert sein: %+v", cfg)
	}
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/tts", cookie, `{"text":"Hallo"}`)
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("tts ohne Konfiguration akzeptiert: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/stt", cookie, "")
	resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("stt ohne Konfiguration akzeptiert: %s", resp.Status)
	}

	// Sprach-/Transkriptionsmodelle konfigurieren.
	body, _ := json.Marshal(map[string]string{"ttsModel": "tts-1", "sttModel": "whisper-1"})
	resp = reqWithCookie(t, http.MethodPut, srv.URL+"/api/admin/settings", cookie, string(body))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("settings setzen: %s", resp.Status)
	}
	resp = reqWithCookie(t, http.MethodGet, srv.URL+"/api/config", cookie, "")
	if err := json.NewDecoder(resp.Body).Decode(&cfg); err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if !cfg.TTS || !cfg.STT {
		t.Fatalf("audio-features sollten aktiv sein: %+v", cfg)
	}

	// TTS liefert Audio-Bytes mit Content-Type durch.
	body, _ = json.Marshal(map[string]string{"text": "Hallo Welt"})
	resp = reqWithCookie(t, http.MethodPost, srv.URL+"/api/tts", cookie, string(body))
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("tts: %s", resp.Status)
	}
	audio, _ := io.ReadAll(resp.Body)
	ct := resp.Header.Get("Content-Type")
	resp.Body.Close()
	if string(audio) != "RIFFMockAudioWav" {
		t.Fatalf("falsche audio-antwort: %q", string(audio))
	}
	if ct != "audio/wav" {
		t.Fatalf("falscher content-type: %s", ct)
	}

	// STT transkribiert einen Multipart-Upload.
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	fw, err := mw.CreateFormFile("file", "aufnahme.webm")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write([]byte("fakeaudio")); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/api/stt", &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	// login liefert den kompletten Cookie-Header-Wert ("aiui_session=…").
	req.Header.Set("Cookie", cookie)
	resp2, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("stt: %s", resp2.Status)
	}
	var tr struct {
		Text string `json:"text"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&tr); err != nil {
		t.Fatal(err)
	}
	if tr.Text != "Mock-Transkript" {
		t.Fatalf("falsches transkript: %q", tr.Text)
	}
}
