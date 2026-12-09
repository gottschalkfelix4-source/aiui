package server

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/aiui/aiui/internal/provider"
	"github.com/aiui/aiui/internal/store"
)

const maxUploadBytes = 2 << 20 // 2 MiB pro Datei

// chunkText teilt Text in absatzorientierte Chunks von ~900 Zeichen; lange
// Absätze werden hart umbrochen.
func chunkText(content string) []string {
	const limit = 900
	var chunks []string
	var cur strings.Builder
	flush := func() {
		s := strings.TrimSpace(cur.String())
		if s != "" {
			chunks = append(chunks, s)
		}
		cur.Reset()
	}
	for _, para := range strings.Split(content, "\n\n") {
		para = strings.TrimSpace(para)
		if para == "" {
			continue
		}
		if cur.Len() > 0 && cur.Len()+len(para) > limit {
			flush()
		}
		for len(para) > limit {
			cur.WriteString(para[:limit])
			flush()
			para = para[limit:]
		}
		if cur.Len() > 0 {
			cur.WriteString("\n\n")
		}
		cur.WriteString(para)
	}
	flush()
	return chunks
}

// embeddingModel liefert das in den Einstellungen gepflegte Embedding-Modell.
func (s *Server) embeddingModel() string {
	v, _ := s.st.GetSetting("embeddingModel", "")
	return strings.TrimSpace(v)
}

// embedTexts erzeugt Vektoren über den ersten konfigurierten Provider.
func (s *Server) embedTexts(ctx context.Context, texts []string) ([][]float64, error) {
	model := s.embeddingModel()
	if model == "" {
		return nil, errors.New("kein Embedding-Modell konfiguriert (Admin → Einstellungen)")
	}
	rows, err := s.st.ListProviders()
	if err != nil || len(rows) == 0 {
		return nil, errors.New("kein Provider konfiguriert")
	}
	client := provider.NewClient(s.providerConfig(&rows[0]))
	ctx, cancel := provider.DefaultTimeoutCtx(ctx)
	defer cancel()
	return client.Embeddings(ctx, provider.EmbeddingsRequest{Model: model, Input: texts})
}

func (s *Server) handleListKnowledge(w http.ResponseWriter, _ *http.Request) {
	list, err := s.st.ListKnowledge()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if list == nil {
		list = []store.KnowledgeBase{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleCreateKnowledge(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decodeJSON(r, &req); err != nil || strings.TrimSpace(req.Name) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Name fehlt"})
		return
	}
	k, err := s.st.CreateKnowledge(strings.TrimSpace(req.Name))
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, k)
}

func (s *Server) handleDeleteKnowledge(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteKnowledge(chi.URLParam(r, "id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) handleListKnowledgeFiles(w http.ResponseWriter, r *http.Request) {
	list, err := s.st.ListKnowledgeFiles(chi.URLParam(r, "id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if list == nil {
		list = []store.KnowledgeFile{}
	}
	writeJSON(w, http.StatusOK, list)
}

// handleUploadKnowledgeFile nimmt eine Textdatei (multipart) entgegen, zerlegt
// sie in Chunks, bettet sie ein und legt sie in der Wissensbasis ab.
func (s *Server) handleUploadKnowledgeFile(w http.ResponseWriter, r *http.Request) {
	kbID := chi.URLParam(r, "id")
	if _, err := s.st.GetKnowledge(kbID); err != nil {
		writeErr(w, err)
		return
	}
	if err := r.ParseMultipartForm(maxUploadBytes); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Upload fehlgeschlagen"})
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Datei fehlt"})
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxUploadBytes+1))
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Datei konnte nicht gelesen werden"})
		return
	}
	if len(raw) > maxUploadBytes {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Datei zu groß (max. 2 MiB)"})
		return
	}
	peek := raw
	if len(peek) > 8192 {
		peek = peek[:8192]
	}
	if strings.ContainsRune(string(peek), 0) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "nur Textdateien werden unterstützt"})
		return
	}
	content := strings.TrimSpace(string(raw))
	if content == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Datei ist leer"})
		return
	}
	chunks := chunkText(content)
	vecs, err := s.embedTexts(r.Context(), chunks)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	if len(vecs) != len(chunks) {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "Embedding-Antwort unvollständig"})
		return
	}
	f, err := s.st.AddKnowledgeFile(kbID, header.Filename, content, chunks, vecs)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusCreated, f)
}

func (s *Server) handleDeleteKnowledgeFile(w http.ResponseWriter, r *http.Request) {
	if err := s.st.DeleteKnowledgeFile(chi.URLParam(r, "fid")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
