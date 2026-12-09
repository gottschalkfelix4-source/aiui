package server

import (
	"io"
	"net/http"
	"strings"

	"github.com/aiui/aiui/internal/provider"
	"github.com/aiui/aiui/internal/store"
)

// audioProvider löst den Provider für die Audio-Endpunkte auf: Request >
// einziger konfigurierter Provider (analog zu Completions, ohne Chat-Kontext).
func (s *Server) audioProvider(providerID string) *store.ProviderRow {
	if providerID == "" {
		if rows, err := s.st.ListProviders(); err == nil && len(rows) == 1 {
			providerID = rows[0].ID
		}
	}
	if providerID == "" {
		return nil
	}
	p, err := s.st.GetProvider(providerID)
	if err != nil {
		return nil
	}
	return p
}

// handleTTS wandelt Text über den /audio/speech-Endpoint des Providers in
// Sprache (Read-Aloud wie bei Open WebUI); das Modell kommt aus der
// Einstellung ttsModel (leer = Feature deaktiviert).
func (s *Server) handleTTS(w http.ResponseWriter, r *http.Request) {
	model, _ := s.st.GetSetting("ttsModel", "")
	if strings.TrimSpace(model) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Read-Aloud ist nicht konfiguriert (Admin-Panel: Einstellungen)"})
		return
	}
	var req struct {
		Text       string `json:"text"`
		ProviderID string `json:"providerId"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Anfrage"})
		return
	}
	req.Text = strings.TrimSpace(req.Text)
	if req.Text == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Text übergeben"})
		return
	}
	p := s.audioProvider(req.ProviderID)
	if p == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Provider konfiguriert"})
		return
	}
	ctx, cancel := provider.DefaultTimeoutCtx(r.Context())
	defer cancel()
	resp, err := provider.NewClient(s.providerConfig(p)).Speech(ctx, provider.SpeechRequest{
		Model: model,
		Input: req.Text,
		Voice: "alloy",
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	defer resp.Body.Close()
	if ct := resp.Header.Get("Content-Type"); ct != "" {
		w.Header().Set("Content-Type", ct)
	} else {
		w.Header().Set("Content-Type", "audio/wav")
	}
	_, _ = io.Copy(w, resp.Body)
}

// handleSTT transkribiert Audio über den /audio/transcriptions-Endpoint des
// Providers (Diktat im Composer); das Modell kommt aus der Einstellung
// sttModel (leer = Feature deaktiviert).
func (s *Server) handleSTT(w http.ResponseWriter, r *http.Request) {
	model, _ := s.st.GetSetting("sttModel", "")
	if strings.TrimSpace(model) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Diktat ist nicht konfiguriert (Admin-Panel: Einstellungen)"})
		return
	}
	p := s.audioProvider(r.URL.Query().Get("providerId"))
	if p == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "kein Provider konfiguriert"})
		return
	}
	if err := r.ParseMultipartForm(25 << 20); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "ungültige Audio-Übertragung"})
		return
	}
	files := r.MultipartForm.File["file"]
	if len(files) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "keine Audiodatei übermittelt"})
		return
	}
	src, err := files[0].Open()
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Audiodatei konnte nicht gelesen werden"})
		return
	}
	defer src.Close()
	audio, err := io.ReadAll(io.LimitReader(src, 25<<20))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Audiodatei konnte nicht gelesen werden"})
		return
	}
	filename := files[0].Filename
	if filename == "" {
		filename = "aufnahme.webm"
	}
	mime := files[0].Header.Get("Content-Type")
	if mime == "" {
		mime = "application/octet-stream"
	}
	ctx, cancel := provider.DefaultTimeoutCtx(r.Context())
	defer cancel()
	text, err := provider.NewClient(s.providerConfig(p)).Transcribe(ctx, model, filename, mime, audio)
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"text": text})
}
