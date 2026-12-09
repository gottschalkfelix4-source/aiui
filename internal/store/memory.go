package store

import (
	"database/sql"
	"errors"
)

// Memory ist eine Nutzer-Merknotiz (wie das Memory-Feature von Open WebUI):
// Fakten über den Nutzer, die dem Assistenten als System-Kontext mitgegeben
// werden. Im offenen Modus gehören alle Memories dem synthesisierten Nutzer
// "local".
type Memory struct {
	ID        string `json:"id"`
	UserID    string `json:"userId"`
	Content   string `json:"content"`
	CreatedAt int64  `json:"createdAt"`
	UpdatedAt int64  `json:"updatedAt"`
}

func (s *Store) ListMemories(userID string) ([]Memory, error) {
	rows, err := s.db.Query(
		`SELECT id, user_id, content, created_at, updated_at
		 FROM memories WHERE user_id = ? ORDER BY updated_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Memory
	for rows.Next() {
		var m Memory
		if err := rows.Scan(&m.ID, &m.UserID, &m.Content, &m.CreatedAt, &m.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (s *Store) CreateMemory(userID, content string) (*Memory, error) {
	m := &Memory{ID: newID(), UserID: userID, Content: content, CreatedAt: now(), UpdatedAt: now()}
	if _, err := s.db.Exec(`INSERT INTO memories (id, user_id, content, created_at, updated_at) VALUES (?, ?, ?, ?, ?)`,
		m.ID, m.UserID, m.Content, m.CreatedAt, m.UpdatedAt); err != nil {
		return nil, err
	}
	return m, nil
}

func (s *Store) UpdateMemory(id, content string) (*Memory, error) {
	if _, err := s.db.Exec(`UPDATE memories SET content = ?, updated_at = ? WHERE id = ?`,
		content, now(), id); err != nil {
		return nil, err
	}
	var m Memory
	err := s.db.QueryRow(
		`SELECT id, user_id, content, created_at, updated_at FROM memories WHERE id = ?`, id).
		Scan(&m.ID, &m.UserID, &m.Content, &m.CreatedAt, &m.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &m, err
}

func (s *Store) DeleteMemory(id string) error {
	res, err := s.db.Exec(`DELETE FROM memories WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("nicht gefunden")
	}
	return nil
}
