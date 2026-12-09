package store

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// User ist ein Konto für Login und Admin-Zugriff.
type User struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	Email        string `json:"email"`
	Role         string `json:"role"` // "admin" | "user"
	CreatedAt    int64  `json:"createdAt"`
	LastActiveAt int64  `json:"lastActiveAt"`
}

// ProviderRow ist ein zur Laufzeit verwaltbares OpenAI-kompatibles Backend.
type ProviderRow struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	BaseURL   string `json:"baseUrl"`
	APIKey    string `json:"apiKey"`
	CreatedAt int64  `json:"createdAt"`
}

// ---------------------------------------------------------------- Passwörter

const pbkdf2Iterations = 120_000

// pbkdf2Key ist ein reines-Go-PBKDF2 (HMAC-SHA256), damit die Instanz
// ohne externe Abhängigkeiten auskommt.
func pbkdf2Key(password string, salt []byte, iterations int) []byte {
	mac := hmac.New(sha256.New, []byte(password))
	mac.Write(salt)
	u := mac.Sum(nil)
	out := make([]byte, len(u))
	copy(out, u)
	for i := 1; i < iterations; i++ {
		mac.Reset()
		mac.Write(u)
		u = mac.Sum(nil)
		for j := range out {
			out[j] ^= u[j]
		}
	}
	return out
}

func hashPassword(password string) (string, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	sum := pbkdf2Key(password, salt, pbkdf2Iterations)
	return fmt.Sprintf("pbkdf2$%d$%s$%s", pbkdf2Iterations, hex.EncodeToString(salt), hex.EncodeToString(sum)), nil
}

// CheckPassword prüft ein Passwort gegen einen gespeicherten Hash.
func CheckPassword(password, stored string) bool { return checkPassword(password, stored) }

func checkPassword(password, stored string) bool {
	parts := strings.Split(stored, "$")
	if len(parts) != 4 || parts[0] != "pbkdf2" {
		return false
	}
	iters, err := strconv.Atoi(parts[1])
	if err != nil || iters <= 0 {
		return false
	}
	salt, err := hex.DecodeString(parts[2])
	if err != nil {
		return false
	}
	want, err := hex.DecodeString(parts[3])
	if err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(pbkdf2Key(password, salt, iters), want) == 1
}

// ------------------------------------------------------------------- users

func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) ListUsers() ([]User, error) {
	rows, err := s.db.Query(
		`SELECT id, name, email, role, created_at, last_active_at FROM users ORDER BY created_at`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.LastActiveAt); err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (s *Store) GetUser(id string) (*User, error) {
	var u User
	err := s.db.QueryRow(
		`SELECT id, name, email, role, created_at, last_active_at FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.LastActiveAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// GetUserByLogin findet einen Konto per E-Mail oder Benutzername.
func (s *Store) GetUserByLogin(login string) (*User, error) {
	var u User
	err := s.db.QueryRow(
		`SELECT id, name, email, role, created_at, last_active_at FROM users
		 WHERE email = ? OR name = ?`, login, login).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.LastActiveAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &u, err
}

// GetUserWithPassword liefert das Konto inkl. Passwort-Hash (nur Login).
func (s *Store) GetUserWithPassword(login string) (*User, string, error) {
	var u User
	var hash string
	err := s.db.QueryRow(
		`SELECT id, name, email, role, created_at, last_active_at, password_hash FROM users
		 WHERE email = ? OR name = ?`, login, login).
		Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.CreatedAt, &u.LastActiveAt, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", ErrNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return &u, hash, nil
}

// GetUserPasswordHash liefert nur den Passwort-Hash eines Kontos
// (für Login und Passwort-Änderung über /api/account).
func (s *Store) GetUserPasswordHash(id string) (string, error) {
	var hash string
	err := s.db.QueryRow(`SELECT password_hash FROM users WHERE id = ?`, id).Scan(&hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotFound
	}
	return hash, err
}

func validRole(role string) bool { return role == "admin" || role == "user" }

func (s *Store) CreateUser(name, email, password, role string) (*User, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("Name fehlt")
	}
	if password == "" {
		return nil, errors.New("Passwort fehlt")
	}
	if !validRole(role) {
		role = "user"
	}
	if err := s.checkEmailFree(email, ""); err != nil {
		return nil, err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	u := &User{ID: newID(), Name: strings.TrimSpace(name), Email: strings.TrimSpace(email), Role: role, CreatedAt: now()}
	_, err = s.db.Exec(
		`INSERT INTO users (id, name, email, password_hash, role, created_at, last_active_at)
		 VALUES (?, ?, ?, ?, ?, ?, 0)`,
		u.ID, u.Name, u.Email, hash, u.Role, u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Store) UpdateUser(id string, name, email, role, password *string) (*User, error) {
	u, err := s.GetUser(id)
	if err != nil {
		return nil, err
	}
	if name != nil && strings.TrimSpace(*name) != "" {
		u.Name = strings.TrimSpace(*name)
	}
	if email != nil {
		if err := s.checkEmailFree(*email, id); err != nil {
			return nil, err
		}
		u.Email = strings.TrimSpace(*email)
	}
	if role != nil && validRole(*role) {
		u.Role = *role
	}
	if password != nil && *password != "" {
		hash, err := hashPassword(*password)
		if err != nil {
			return nil, err
		}
		if _, err := s.db.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, hash, id); err != nil {
			return nil, err
		}
	}
	_, err = s.db.Exec(`UPDATE users SET name = ?, email = ?, role = ? WHERE id = ?`,
		u.Name, u.Email, u.Role, id)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (s *Store) DeleteUser(id string) error {
	if _, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, id); err != nil {
		return err
	}
	res, err := s.db.Exec(`DELETE FROM users WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

func (s *Store) TouchUser(id string) error {
	_, err := s.db.Exec(`UPDATE users SET last_active_at = ? WHERE id = ?`, now(), id)
	return err
}

func (s *Store) checkEmailFree(email, exceptID string) error {
	if email == "" {
		return nil
	}
	var n int
	err := s.db.QueryRow(
		`SELECT COUNT(*) FROM users WHERE email = ? AND id <> ?`, email, exceptID).Scan(&n)
	if err != nil {
		return err
	}
	if n > 0 {
		return errors.New("E-Mail-Adresse wird bereits verwendet")
	}
	return nil
}

// ---------------------------------------------------------------- sessions

func (s *Store) CreateSession(userID string, ttl time.Duration) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := hex.EncodeToString(b)
	_, err := s.db.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, now()+ttl.Milliseconds())
	if err != nil {
		return "", err
	}
	return token, nil
}

// GetSession liefert die Session inkl. Ablaufprüfung; abgelaufene Sessions
// werden beim Lesen verworfen.
func (s *Store) GetSession(token string) (*User, error) {
	var userID string
	var expires int64
	err := s.db.QueryRow(`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token).
		Scan(&userID, &expires)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if expires < now() {
		_, _ = s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return nil, ErrNotFound
	}
	return s.GetUser(userID)
}

func (s *Store) DeleteSession(token string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func (s *Store) DeleteUserSessions(userID string) error {
	_, err := s.db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

// ---------------------------------------------------------------- settings

func (s *Store) GetSetting(key, def string) (string, error) {
	var v string
	err := s.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	return v, err
}

func (s *Store) SetSetting(key, value string) error {
	_, err := s.db.Exec(
		`INSERT INTO settings (key, value) VALUES (?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	return err
}

func (s *Store) AllSettings() (map[string]string, error) {
	rows, err := s.db.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, rows.Err()
}

// ---------------------------------------------------------------- providers

func (s *Store) CountProviders() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM providers`).Scan(&n)
	return n, err
}

func (s *Store) ListProviders() ([]ProviderRow, error) {
	rows, err := s.db.Query(
		`SELECT id, name, base_url, api_key, created_at FROM providers ORDER BY created_at, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ProviderRow
	for rows.Next() {
		var p ProviderRow
		if err := rows.Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) GetProvider(id string) (*ProviderRow, error) {
	var p ProviderRow
	err := s.db.QueryRow(
		`SELECT id, name, base_url, api_key, created_at FROM providers WHERE id = ?`, id).
		Scan(&p.ID, &p.Name, &p.BaseURL, &p.APIKey, &p.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	return &p, err
}

// CreateProvider legt einen Anbieter an; leere ID erzeugt eine neue.
func (s *Store) CreateProvider(id, name, baseURL, apiKey string) (*ProviderRow, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("Name fehlt")
	}
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("Base-URL fehlt")
	}
	if id == "" {
		id = newID()
	}
	var exists int
	if err := s.db.QueryRow(`SELECT COUNT(*) FROM providers WHERE id = ?`, id).Scan(&exists); err != nil {
		return nil, err
	}
	if exists > 0 {
		return nil, fmt.Errorf("Provider-ID %q existiert bereits", id)
	}
	p := &ProviderRow{ID: id, Name: strings.TrimSpace(name), BaseURL: strings.TrimRight(baseURL, "/"), APIKey: apiKey, CreatedAt: now()}
	_, err := s.db.Exec(
		`INSERT INTO providers (id, name, base_url, api_key, created_at) VALUES (?, ?, ?, ?, ?)`,
		p.ID, p.Name, p.BaseURL, p.APIKey, p.CreatedAt)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) UpdateProvider(id string, name, baseURL, apiKey *string) (*ProviderRow, error) {
	p, err := s.GetProvider(id)
	if err != nil {
		return nil, err
	}
	if name != nil && strings.TrimSpace(*name) != "" {
		p.Name = strings.TrimSpace(*name)
	}
	if baseURL != nil && strings.TrimSpace(*baseURL) != "" {
		p.BaseURL = strings.TrimRight(strings.TrimSpace(*baseURL), "/")
	}
	if apiKey != nil {
		p.APIKey = *apiKey
	}
	_, err = s.db.Exec(`UPDATE providers SET name = ?, base_url = ?, api_key = ? WHERE id = ?`,
		p.Name, p.BaseURL, p.APIKey, id)
	if err != nil {
		return nil, err
	}
	return p, nil
}

func (s *Store) DeleteProvider(id string) error {
	res, err := s.db.Exec(`DELETE FROM providers WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
