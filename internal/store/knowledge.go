package store

import (
	"database/sql"
	"encoding/binary"
	"errors"
	"math"
	"sort"
)

// KnowledgeBase ist eine Wissensbasis (wie die Knowledge-Bases von Open
// WebUI): Dateiinhalte werden in Chunks zerlegt und als Vektoren abgelegt.
type KnowledgeBase struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	CreatedAt  int64  `json:"createdAt"`
	FileCount  int    `json:"fileCount"`
	ChunkCount int    `json:"chunkCount"`
}

type KnowledgeFile struct {
	ID         string `json:"id"`
	KbID       string `json:"kbId"`
	Name       string `json:"name"`
	CreatedAt  int64  `json:"createdAt"`
	ChunkCount int    `json:"chunkCount"`
}

func (s *Store) ListKnowledge() ([]KnowledgeBase, error) {
	rows, err := s.db.Query(
		`SELECT k.id, k.name, k.created_at,
		        (SELECT COUNT(*) FROM knowledge_files f WHERE f.kb_id = k.id),
		        (SELECT COUNT(*) FROM knowledge_chunks c WHERE c.kb_id = k.id)
		 FROM knowledge k ORDER BY k.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KnowledgeBase
	for rows.Next() {
		var k KnowledgeBase
		if err := rows.Scan(&k.ID, &k.Name, &k.CreatedAt, &k.FileCount, &k.ChunkCount); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

func (s *Store) CreateKnowledge(name string) (*KnowledgeBase, error) {
	k := &KnowledgeBase{ID: newID(), Name: name, CreatedAt: now()}
	if _, err := s.db.Exec(`INSERT INTO knowledge (id, name, created_at) VALUES (?, ?, ?)`,
		k.ID, k.Name, k.CreatedAt); err != nil {
		return nil, err
	}
	return k, nil
}

func (s *Store) GetKnowledge(id string) (*KnowledgeBase, error) {
	var k KnowledgeBase
	var files, chunks int
	err := s.db.QueryRow(
		`SELECT id, name, created_at,
		        (SELECT COUNT(*) FROM knowledge_files f WHERE f.kb_id = knowledge.id),
		        (SELECT COUNT(*) FROM knowledge_chunks c WHERE c.kb_id = knowledge.id)
		 FROM knowledge WHERE id = ?`, id).
		Scan(&k.ID, &k.Name, &k.CreatedAt, &files, &chunks)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	k.FileCount = files
	k.ChunkCount = chunks
	return &k, nil
}

func (s *Store) DeleteKnowledge(id string) error {
	if _, err := s.db.Exec(`DELETE FROM knowledge_chunks WHERE kb_id = ?`, id); err != nil {
		return err
	}
	if _, err := s.db.Exec(`DELETE FROM knowledge_files WHERE kb_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM knowledge WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("nicht gefunden")
	}
	return nil
}

func (s *Store) ListKnowledgeFiles(kbID string) ([]KnowledgeFile, error) {
	rows, err := s.db.Query(
		`SELECT f.id, f.kb_id, f.name, f.created_at,
		        (SELECT COUNT(*) FROM knowledge_chunks c WHERE c.file_id = f.id)
		 FROM knowledge_files f WHERE f.kb_id = ? ORDER BY f.name`, kbID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []KnowledgeFile
	for rows.Next() {
		var f KnowledgeFile
		if err := rows.Scan(&f.ID, &f.KbID, &f.Name, &f.CreatedAt, &f.ChunkCount); err != nil {
			return nil, err
		}
		out = append(out, f)
	}
	return out, rows.Err()
}

// AddKnowledgeFile legt eine Datei samt ihrer bereits eingebetteten Chunks ab.
func (s *Store) AddKnowledgeFile(kbID, name, content string, chunkTexts []string, vecs [][]float64) (*KnowledgeFile, error) {
	f := &KnowledgeFile{ID: newID(), KbID: kbID, Name: name, CreatedAt: now(), ChunkCount: len(chunkTexts)}
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`INSERT INTO knowledge_files (id, kb_id, name, content, created_at) VALUES (?, ?, ?, ?, ?)`,
		f.ID, kbID, name, content, f.CreatedAt); err != nil {
		return nil, err
	}
	for i, text := range chunkTexts {
		if _, err := tx.Exec(`INSERT INTO knowledge_chunks (id, kb_id, file_id, content, embedding) VALUES (?, ?, ?, ?, ?)`,
			newID(), kbID, f.ID, text, encodeVec(vecs[i])); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return f, nil
}

func (s *Store) DeleteKnowledgeFile(id string) error {
	if _, err := s.db.Exec(`DELETE FROM knowledge_chunks WHERE file_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM knowledge_files WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("nicht gefunden")
	}
	return nil
}

type knowledgeChunk struct {
	Content string
	Vec     []float64
}

// SearchKnowledge liefert die topK inhaltlich nächstliegendsten Chunks der
// angegebenen Wissensbasen (Cosine-Ähnlichkeit gegen den Frage-Vektor).
func (s *Store) SearchKnowledge(kbIDs []string, queryVec []float64, topK int) ([]string, error) {
	if len(kbIDs) == 0 {
		return nil, nil
	}
	args := make([]any, 0, len(kbIDs))
	in := ""
	for _, id := range kbIDs {
		if in != "" {
			in += ","
		}
		in += "?"
		args = append(args, id)
	}
	rows, err := s.db.Query(
		`SELECT content, embedding FROM knowledge_chunks WHERE kb_id IN (`+in+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type scored struct {
		content string
		score   float64
	}
	var all []scored
	for rows.Next() {
		var content string
		var blob []byte
		if err := rows.Scan(&content, &blob); err != nil {
			return nil, err
		}
		all = append(all, scored{content: content, score: cosine(queryVec, decodeVec(blob))})
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].score > all[j].score })
	if topK > 0 && len(all) > topK {
		all = all[:topK]
	}
	out := make([]string, 0, len(all))
	for _, c := range all {
		if c.score > 0 {
			out = append(out, c.content)
		}
	}
	return out, nil
}

func encodeVec(v []float64) []byte {
	b := make([]byte, 4*len(v))
	for i, f := range v {
		binary.LittleEndian.PutUint32(b[4*i:], math.Float32bits(float32(f)))
	}
	return b
}

func decodeVec(b []byte) []float64 {
	out := make([]float64, len(b)/4)
	for i := range out {
		out[i] = float64(math.Float32frombits(binary.LittleEndian.Uint32(b[4*i:])))
	}
	return out
}

func cosine(a, b []float64) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += a[i] * b[i]
		na += a[i] * a[i]
		nb += b[i] * b[i]
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}
