package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"os"
	"path"
	"time"

	_ "modernc.org/sqlite"
)

var ErrNotFound = errors.New("nicht gefunden")

type Chat struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	SystemPrompt string `json:"systemPrompt"`
	ProviderID   string `json:"providerId"`
	Model        string `json:"model"`
	CreatedAt    int64  `json:"createdAt"`
	UpdatedAt    int64  `json:"updatedAt"`
}

type Message struct {
	ID        string `json:"id"`
	ChatID    string `json:"chatId"`
	ParentID  string `json:"parentId"`
	Role      string `json:"role"`
	Content   string `json:"content"`
	Active    bool   `json:"active"`
	Model     string `json:"model"`
	Error     string `json:"error"`
	CreatedAt int64  `json:"createdAt"`
}

type Store struct {
	db *sql.DB
}

func Open(dir string) (*Store, error) {
	if err := ensureDir(dir); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path.Join(dir, "aiui.db"))
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1) // SQLite: eine Verbindung vermeidet Lock-Konflikte

	// PRAGMAs sind Best-Effort: WAL scheitert z. B. auf manchen FUSE-Mounts
	// (Unraid /mnt/user); die DB funktioniert dann im Default-Modus weiter.
	for _, stmt := range []string{
		"PRAGMA journal_mode=WAL",
		"PRAGMA busy_timeout=5000",
		"PRAGMA foreign_keys=ON",
	} {
		if _, err := db.Exec(stmt); err != nil {
			log.Printf("warn: %s: %v", stmt, err)
		}
	}

	for _, stmt := range []string{
		`CREATE TABLE IF NOT EXISTS chats (
			id            TEXT PRIMARY KEY,
			title         TEXT NOT NULL DEFAULT 'Neuer Chat',
			system_prompt TEXT NOT NULL DEFAULT '',
			provider_id   TEXT NOT NULL DEFAULT '',
			model         TEXT NOT NULL DEFAULT '',
			created_at    INTEGER NOT NULL,
			updated_at    INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS messages (
			id         TEXT PRIMARY KEY,
		 chat_id    TEXT NOT NULL REFERENCES chats(id) ON DELETE CASCADE,
			parent_id  TEXT,
			role       TEXT NOT NULL,
			content    TEXT NOT NULL DEFAULT '',
			is_active  INTEGER NOT NULL DEFAULT 1,
			model      TEXT NOT NULL DEFAULT '',
			error      TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		)`,
		"CREATE INDEX IF NOT EXISTS idx_messages_chat ON messages(chat_id)",
		"CREATE INDEX IF NOT EXISTS idx_messages_parent ON messages(parent_id)",
	} {
		if _, err := db.Exec(stmt); err != nil {
			return nil, fmt.Errorf("schema: %w (Schreibrechte auf %s prüfen?)", err, path.Join(dir, "aiui.db"))
		}
	}
	return &Store{db: db}, nil
}

func (s *Store) Close() error { return s.db.Close() }

func newID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func now() int64 { return time.Now().UnixMilli() }

// ---------------------------------------------------------------- chats

func (s *Store) CreateChat(title, systemPrompt, providerID, model string) (*Chat, error) {
	if title == "" {
		title = "Neuer Chat"
	}
	c := &Chat{
		ID:           newID(),
		Title:        title,
		SystemPrompt: systemPrompt,
		ProviderID:   providerID,
		Model:        model,
		CreatedAt:    now(),
		UpdatedAt:    now(),
	}
	_, err := s.db.Exec(
		`INSERT INTO chats (id, title, system_prompt, provider_id, model, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		c.ID, c.Title, c.SystemPrompt, c.ProviderID, c.Model, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) ListChats() ([]Chat, error) {
	rows, err := s.db.Query(
		`SELECT id, title, system_prompt, provider_id, model, created_at, updated_at
		 FROM chats ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Chat
	for rows.Next() {
		var c Chat
		if err := rows.Scan(&c.ID, &c.Title, &c.SystemPrompt, &c.ProviderID, &c.Model, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (s *Store) GetChat(id string) (*Chat, error) {
	var c Chat
	err := s.db.QueryRow(
		`SELECT id, title, system_prompt, provider_id, model, created_at, updated_at
		 FROM chats WHERE id = ?`, id).
		Scan(&c.ID, &c.Title, &c.SystemPrompt, &c.ProviderID, &c.Model, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &c, err
}

func (s *Store) UpdateChat(id string, title, systemPrompt, providerID, model *string) (*Chat, error) {
	c, err := s.GetChat(id)
	if err != nil {
		return nil, err
	}
	if title != nil && *title != "" {
		c.Title = *title
	}
	if systemPrompt != nil {
		c.SystemPrompt = *systemPrompt
	}
	if providerID != nil {
		c.ProviderID = *providerID
	}
	if model != nil {
		c.Model = *model
	}
	c.UpdatedAt = now()
	_, err = s.db.Exec(
		`UPDATE chats SET title=?, system_prompt=?, provider_id=?, model=?, updated_at=? WHERE id=?`,
		c.Title, c.SystemPrompt, c.ProviderID, c.Model, c.UpdatedAt, id)
	if err != nil {
		return nil, err
	}
	return c, nil
}

func (s *Store) DeleteChat(id string) error {
	res, err := s.db.Exec(`DELETE FROM chats WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// ------------------------------------------------------------ messages

func (s *Store) AddMessage(chatID, parentID, role, content, model string) (*Message, error) {
	m := &Message{
		ID:        newID(),
		ChatID:    chatID,
		ParentID:  parentID,
		Role:      role,
		Content:   content,
		Active:    true,
		Model:     model,
		CreatedAt: now(),
	}
	_, err := s.db.Exec(
		`INSERT INTO messages (id, chat_id, parent_id, role, content, is_active, model, error, created_at)
		 VALUES (?, ?, ?, ?, ?, 1, ?, '', ?)`,
		m.ID, m.ChatID, nullString(m.ParentID), m.Role, m.Content, m.Model, m.CreatedAt)
	if err != nil {
		return nil, err
	}
	_, err = s.db.Exec(`UPDATE chats SET updated_at = ? WHERE id = ?`, m.CreatedAt, chatID)
	return m, err
}

func (s *Store) UpdateMessage(id, content, model, errMsg string) error {
	_, err := s.db.Exec(
		`UPDATE messages SET content=?, model=?, error=? WHERE id=?`,
		content, model, errMsg, id)
	return err
}

func (s *Store) GetMessage(id string) (*Message, error) {
	var m Message
	var parent, model, errMsg sql.NullString
	var active int
	err := s.db.QueryRow(
		`SELECT id, chat_id, parent_id, role, content, is_active, model, error, created_at
		 FROM messages WHERE id = ?`, id).
		Scan(&m.ID, &m.ChatID, &parent, &m.Role, &m.Content, &active, &model, &errMsg, &m.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	m.ParentID = parent.String
	m.Active = active == 1
	m.Model = model.String
	m.Error = errMsg.String
	return &m, nil
}

// ActivePath returns the active message chain of a chat (root first).
func (s *Store) ActivePath(chatID string) ([]Message, error) {
	msgs, err := s.allMessages(chatID)
	if err != nil {
		return nil, err
	}
	byParent := map[string][]Message{}
	var root *Message
	for i := range msgs {
		m := msgs[i]
		if !m.Active {
			continue
		}
		if m.ParentID == "" {
			if root == nil {
				root = &msgs[i]
			}
			continue
		}
		byParent[m.ParentID] = append(byParent[m.ParentID], msgs[i])
	}
	var out []Message
	cur := root
	for cur != nil {
		out = append(out, *cur)
		children := byParent[cur.ID]
		if len(children) == 0 {
			break
		}
		// Latest active child wins (ties broken by created_at, already sorted).
		cur = &children[len(children)-1]
	}
	return out, nil
}

// LastActiveMessage returns the newest active message of the chat, if any.
func (s *Store) LastActiveMessage(chatID string) (*Message, error) {
	p, err := s.ActivePath(chatID)
	if err != nil || len(p) == 0 {
		return nil, err
	}
	return &p[len(p)-1], nil
}

// Variants returns all messages sharing the same parent as the given message
// (oldest first), including inactive ones.
func (s *Store) Variants(chatID, messageID string) ([]Message, error) {
	m, err := s.GetMessage(messageID)
	if err != nil {
		return nil, err
	}
	return s.siblings(chatID, m.ParentID)
}

func (s *Store) siblings(chatID, parentID string) ([]Message, error) {
	msgs, err := s.allMessages(chatID)
	if err != nil {
		return nil, err
	}
	var out []Message
	for _, m := range msgs {
		if m.ParentID == parentID {
			out = append(out, m)
		}
	}
	return out, nil
}

// SetActive toggles the active flag of a single message. Inactive messages
// drop off the active path together with their whole subtree, so deactivating
// a replaced message is enough to hide its descendants.
func (s *Store) SetActive(messageID string, active bool) error {
	v := 0
	if active {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE messages SET is_active = ? WHERE id = ?`, v, messageID)
	return err
}

func (s *Store) allMessages(chatID string) ([]Message, error) {
	rows, err := s.db.Query(
		`SELECT id, chat_id, parent_id, role, content, is_active, model, error, created_at
		 FROM messages WHERE chat_id = ? ORDER BY created_at, id`, chatID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Message
	for rows.Next() {
		var m Message
		var parent, model, errMsg sql.NullString
		var active int
		if err := rows.Scan(&m.ID, &m.ChatID, &parent, &m.Role, &m.Content, &active, &model, &errMsg, &m.CreatedAt); err != nil {
			return nil, err
		}
		m.ParentID = parent.String
		m.Active = active == 1
		m.Model = model.String
		m.Error = errMsg.String
		out = append(out, m)
	}
	return out, rows.Err()
}

// VariantCounts counts, for every active message, how many siblings share
// its parent (i.e. how many variants exist for that message).
func (s *Store) VariantCounts(chatID string) (map[string]int, error) {
	msgs, err := s.allMessages(chatID)
	if err != nil {
		return nil, err
	}
	perParent := map[string]int{}
	for _, m := range msgs {
		perParent[m.ParentID]++
	}
	out := map[string]int{}
	for _, m := range msgs {
		if m.Active {
			out[m.ID] = perParent[m.ParentID]
		}
	}
	return out, nil
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0o755)
}
