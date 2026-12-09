package store

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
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
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	SystemPrompt string   `json:"systemPrompt"`
	ProviderID   string   `json:"providerId"`
	Model        string   `json:"model"`
	Temperature  float64  `json:"temperature"`
	TopP         float64  `json:"topP"`
	MaxTokens    int      `json:"maxTokens"`
	Pinned       bool     `json:"pinned"`
	Archived     bool     `json:"archived"`
	KnowledgeIDs []string `json:"knowledgeIds"`
	WebSearch    bool     `json:"webSearch"`
	CreatedAt    int64    `json:"createdAt"`
	UpdatedAt    int64    `json:"updatedAt"`
}

// ChatPatch beschreibt die zu ändernden Felder eines Chats (nil = unverändert).
type ChatPatch struct {
	Title        *string
	SystemPrompt *string
	ProviderID   *string
	Model        *string
	Temperature  *float64
	TopP         *float64
	MaxTokens    *int
	Pinned       *bool
	Archived     *bool
	KnowledgeIDs *[]string
	WebSearch    *bool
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
			temperature   REAL NOT NULL DEFAULT 0,
			top_p         REAL NOT NULL DEFAULT 0,
			max_tokens    INTEGER NOT NULL DEFAULT 0,
			pinned        INTEGER NOT NULL DEFAULT 0,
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
		`CREATE TABLE IF NOT EXISTS users (
			id            TEXT PRIMARY KEY,
			name          TEXT NOT NULL,
			email         TEXT NOT NULL DEFAULT '',
			password_hash TEXT NOT NULL,
			role          TEXT NOT NULL DEFAULT 'user',
			created_at    INTEGER NOT NULL,
			last_active_at INTEGER NOT NULL DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token      TEXT PRIMARY KEY,
			user_id    TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			expires_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key   TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS providers (
			id         TEXT PRIMARY KEY,
			name       TEXT NOT NULL,
			base_url   TEXT NOT NULL,
			api_key    TEXT NOT NULL DEFAULT '',
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS prompts (
			id          TEXT PRIMARY KEY,
			user_id     TEXT NOT NULL DEFAULT '',
			title       TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			content     TEXT NOT NULL DEFAULT '',
			created_at  INTEGER NOT NULL,
			updated_at  INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge (
			id         TEXT PRIMARY KEY,
			name       TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge_files (
			id         TEXT PRIMARY KEY,
			kb_id      TEXT NOT NULL REFERENCES knowledge(id) ON DELETE CASCADE,
			name       TEXT NOT NULL,
			content    TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS knowledge_chunks (
			id         TEXT PRIMARY KEY,
			kb_id      TEXT NOT NULL,
			file_id    TEXT NOT NULL,
			content    TEXT NOT NULL,
			embedding  BLOB NOT NULL
		)`,
		"CREATE INDEX IF NOT EXISTS idx_chunks_kb ON knowledge_chunks(kb_id)",
		"CREATE INDEX IF NOT EXISTS idx_files_kb ON knowledge_files(kb_id)",
		`CREATE TABLE IF NOT EXISTS memories (
			id         TEXT PRIMARY KEY,
			user_id    TEXT NOT NULL DEFAULT 'local',
			content    TEXT NOT NULL,
			created_at INTEGER NOT NULL,
			updated_at INTEGER NOT NULL
		)`,
		"CREATE INDEX IF NOT EXISTS idx_memories_user ON memories(user_id)",
		`CREATE TABLE IF NOT EXISTS groups (
			id         TEXT PRIMARY KEY,
			name       TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS group_members (
			group_id TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
			user_id  TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
			PRIMARY KEY (group_id, user_id)
		)`,
		`CREATE TABLE IF NOT EXISTS group_models (
			group_id TEXT NOT NULL REFERENCES groups(id) ON DELETE CASCADE,
			pattern  TEXT NOT NULL,
			PRIMARY KEY (group_id, pattern)
		)`,
		`CREATE TABLE IF NOT EXISTS custom_models (
			id          TEXT PRIMARY KEY,
			provider_id TEXT NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
			model_id    TEXT NOT NULL,
			name        TEXT NOT NULL,
			created_at  INTEGER NOT NULL
		)`,
	} {
		if _, err := db.Exec(stmt); err != nil {
			return nil, fmt.Errorf("schema: %w (Schreibrechte auf %s prüfen?)", err, path.Join(dir, "aiui.db"))
		}
	}
	if err := migrateChatColumns(db); err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

var chatMigrations = []struct {
	column string
	ddl    string
}{
	{"temperature", `ALTER TABLE chats ADD COLUMN temperature REAL NOT NULL DEFAULT 0`},
	{"top_p", `ALTER TABLE chats ADD COLUMN top_p REAL NOT NULL DEFAULT 0`},
	{"max_tokens", `ALTER TABLE chats ADD COLUMN max_tokens INTEGER NOT NULL DEFAULT 0`},
	{"pinned", `ALTER TABLE chats ADD COLUMN pinned INTEGER NOT NULL DEFAULT 0`},
	{"archived", `ALTER TABLE chats ADD COLUMN archived INTEGER NOT NULL DEFAULT 0`},
	{"knowledge_ids", `ALTER TABLE chats ADD COLUMN knowledge_ids TEXT NOT NULL DEFAULT ''`},
	{"web_search", `ALTER TABLE chats ADD COLUMN web_search INTEGER NOT NULL DEFAULT 0`},
}

// migrateChatColumns ergänzt Spalten, die nach dem ersten Release dazugekommen
// sind; CREATE TABLE IF NOT EXISTS verändert bestehende Tabellen nicht.
func migrateChatColumns(db *sql.DB) error {
	rows, err := db.Query(`PRAGMA table_info(chats)`)
	if err != nil {
		return err
	}
	have := map[string]bool{}
	for rows.Next() {
		var cid, notnull, pk int
		var name, ctype string
		var dflt sql.NullString
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			rows.Close()
			return err
		}
		have[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()
	for _, m := range chatMigrations {
		if have[m.column] {
			continue
		}
		if _, err := db.Exec(m.ddl); err != nil {
			return fmt.Errorf("migration %s: %w", m.column, err)
		}
	}
	return nil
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

const chatSelect = `SELECT id, title, system_prompt, provider_id, model,
	temperature, top_p, max_tokens, pinned, archived, knowledge_ids, web_search, created_at, updated_at`

// scanChats liest Chat-Zeilen (chatSelect-Spaltenreihenfolge) ein.
func scanChats(rows *sql.Rows) ([]Chat, error) {
	var out []Chat
	for rows.Next() {
		var c Chat
		var pinned, archived, webSearch int
		var kbIDs string
		if err := rows.Scan(&c.ID, &c.Title, &c.SystemPrompt, &c.ProviderID, &c.Model, &c.Temperature, &c.TopP, &c.MaxTokens, &pinned, &archived, &kbIDs, &webSearch, &c.CreatedAt, &c.UpdatedAt); err != nil {
			return nil, err
		}
		c.Pinned = pinned == 1
		c.Archived = archived == 1
		c.WebSearch = webSearch == 1
		c.KnowledgeIDs = decodeIDs(kbIDs)
		out = append(out, c)
	}
	return out, rows.Err()
}

func decodeIDs(s string) []string {
	if s == "" {
		return nil
	}
	var ids []string
	if err := json.Unmarshal([]byte(s), &ids); err != nil {
		return nil
	}
	return ids
}

func encodeIDs(ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	b, err := json.Marshal(ids)
	if err != nil {
		return ""
	}
	return string(b)
}

func (s *Store) ListChats() ([]Chat, error) {
	rows, err := s.db.Query(chatSelect + ` FROM chats ORDER BY updated_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanChats(rows)
}

// SearchChats findet Chats über Titel und Inhalt der aktiven Nachrichtenkette
// (LIKE-Suche, wie die Chat-Suche von Open WebUI).
func (s *Store) SearchChats(query string) ([]Chat, error) {
	like := "%" + query + "%"
	rows, err := s.db.Query(
		`SELECT c.id, c.title, c.system_prompt, c.provider_id, c.model,
		        c.temperature, c.top_p, c.max_tokens, c.pinned, c.archived, c.knowledge_ids, c.web_search, c.created_at, c.updated_at
		 FROM chats c
		 LEFT JOIN messages m ON m.chat_id = c.id AND m.is_active = 1
		 WHERE c.title LIKE ? OR m.content LIKE ?
		 ORDER BY c.updated_at DESC`,
		like, like)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanChats(rows)
}

func (s *Store) GetChat(id string) (*Chat, error) {
	var c Chat
	var pinned, archived, webSearch int
	var kbIDs string
	err := s.db.QueryRow(chatSelect+` FROM chats WHERE id = ?`, id).
		Scan(&c.ID, &c.Title, &c.SystemPrompt, &c.ProviderID, &c.Model, &c.Temperature, &c.TopP, &c.MaxTokens, &pinned, &archived, &kbIDs, &webSearch, &c.CreatedAt, &c.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	c.Pinned = pinned == 1
	c.Archived = archived == 1
	c.WebSearch = webSearch == 1
	c.KnowledgeIDs = decodeIDs(kbIDs)
	return &c, err
}

func (s *Store) UpdateChat(id string, p ChatPatch) (*Chat, error) {
	c, err := s.GetChat(id)
	if err != nil {
		return nil, err
	}
	if p.Title != nil && *p.Title != "" {
		c.Title = *p.Title
	}
	if p.SystemPrompt != nil {
		c.SystemPrompt = *p.SystemPrompt
	}
	if p.ProviderID != nil {
		c.ProviderID = *p.ProviderID
	}
	if p.Model != nil {
		c.Model = *p.Model
	}
	if p.Temperature != nil {
		c.Temperature = *p.Temperature
	}
	if p.TopP != nil {
		c.TopP = *p.TopP
	}
	if p.MaxTokens != nil {
		c.MaxTokens = *p.MaxTokens
	}
	if p.Pinned != nil {
		c.Pinned = *p.Pinned
	}
	if p.Archived != nil {
		c.Archived = *p.Archived
	}
	if p.KnowledgeIDs != nil {
		c.KnowledgeIDs = *p.KnowledgeIDs
	}
	if p.WebSearch != nil {
		c.WebSearch = *p.WebSearch
	}
	c.UpdatedAt = now()
	v, av, wv := 0, 0, 0
	if c.Pinned {
		v = 1
	}
	if c.Archived {
		av = 1
	}
	if c.WebSearch {
		wv = 1
	}
	_, err = s.db.Exec(
		`UPDATE chats SET title=?, system_prompt=?, provider_id=?, model=?, temperature=?, top_p=?, max_tokens=?, pinned=?, archived=?, knowledge_ids=?, web_search=?, updated_at=? WHERE id=?`,
		c.Title, c.SystemPrompt, c.ProviderID, c.Model, c.Temperature, c.TopP, c.MaxTokens, v, av, encodeIDs(c.KnowledgeIDs), wv, c.UpdatedAt, id)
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
