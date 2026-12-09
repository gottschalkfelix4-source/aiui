package store

import (
	"errors"
)

// Prompt ist eine wiederverwendbare Eingabe-Vorlage (wie die Prompts in
// Open WebUI). user_id leer = globaler Prompt (Admin-Bereich).
type Prompt struct {
	ID          string `json:"id"`
	UserID      string `json:"-"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Global      bool   `json:"global"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}

// PromptPatch beschreibt die zu ändernden Felder (nil = unverändert).
type PromptPatch struct {
	Title       *string
	Description *string
	Content     *string
}

const promptColumns = `id, user_id, title, description, content, created_at, updated_at`

// scanPrompt funktioniert sowohl für *sql.Row als auch für *sql.Rows.
type promptScanner interface {
	Scan(dest ...any) error
}

func scanPrompt(rows promptScanner) (*Prompt, error) {
	var p Prompt
	var userID string
	if err := rows.Scan(&p.ID, &userID, &p.Title, &p.Description, &p.Content, &p.CreatedAt, &p.UpdatedAt); err != nil {
		return nil, err
	}
	p.UserID = userID
	p.Global = userID == ""
	return &p, nil
}

// ListPrompts liefert globale plus eigene Prompts.
func (s *Store) ListPrompts(userID string) ([]Prompt, error) {
	rows, err := s.db.Query(
		`SELECT `+promptColumns+` FROM prompts WHERE user_id = '' OR user_id = ? ORDER BY title`,
		userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Prompt
	for rows.Next() {
		p, err := scanPrompt(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *p)
	}
	return out, rows.Err()
}

func (s *Store) GetPrompt(id string) (*Prompt, error) {
	row := s.db.QueryRow(`SELECT `+promptColumns+` FROM prompts WHERE id = ?`, id)
	return scanPrompt(row)
}

func (s *Store) CreatePrompt(userID, title, description, content string) (*Prompt, error) {
	p := &Prompt{
		ID:          newID(),
		UserID:      userID,
		Title:       title,
		Description: description,
		Content:     content,
		CreatedAt:   now(),
		UpdatedAt:   now(),
	}
	_, err := s.db.Exec(
		`INSERT INTO prompts (id, user_id, title, description, content, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.ID, p.UserID, p.Title, p.Description, p.Content, p.CreatedAt, p.UpdatedAt)
	if err != nil {
		return nil, err
	}
	p.Global = p.UserID == ""
	return p, nil
}

func (s *Store) UpdatePrompt(id string, patch PromptPatch) (*Prompt, error) {
	p, err := s.GetPrompt(id)
	if err != nil {
		return nil, err
	}
	if patch.Title != nil && *patch.Title != "" {
		p.Title = *patch.Title
	}
	if patch.Description != nil {
		p.Description = *patch.Description
	}
	if patch.Content != nil {
		p.Content = *patch.Content
	}
	p.UpdatedAt = now()
	_, err = s.db.Exec(
		`UPDATE prompts SET title=?, description=?, content=?, updated_at=? WHERE id=?`,
		p.Title, p.Description, p.Content, p.UpdatedAt, id)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) DeletePrompt(id string) error {
	res, err := s.db.Exec(`DELETE FROM prompts WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return errors.New("nicht gefunden")
	}
	return nil
}
