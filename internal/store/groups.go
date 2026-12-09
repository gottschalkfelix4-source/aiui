package store

import (
	"database/sql"
	"errors"
	"strings"
)

// Group ist eine Benutzergruppe mit Mitgliedschaften und Modell-Freischalten
// (wie die Gruppen/Model-Permissions von Open WebUI). Eine Gruppe ohne
// Model-Einträge schaltet alle Modelle frei; Nutzer ohne Gruppe haben Zugriff
// auf alles (Default offen, wie bei OWUIs Default-Gruppe).
type Group struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	CreatedAt   int64  `json:"createdAt"`
	MemberCount int    `json:"memberCount"`
	ModelCount  int    `json:"modelCount"`
}

// GroupDetail ist eine Gruppe inkl. Mitglieder- und Modell-Listen.
type GroupDetail struct {
	Group
	Members []string `json:"members"`
	Models  []string `json:"models"`
}

func (s *Store) ListGroups() ([]Group, error) {
	rows, err := s.db.Query(
		`SELECT g.id, g.name, g.created_at,
		        (SELECT COUNT(*) FROM group_members m WHERE m.group_id = g.id),
		        (SELECT COUNT(*) FROM group_models gm WHERE gm.group_id = g.id)
		 FROM groups g ORDER BY g.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Group
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.CreatedAt, &g.MemberCount, &g.ModelCount); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (s *Store) GetGroup(id string) (*GroupDetail, error) {
	var g Group
	err := s.db.QueryRow(
		`SELECT id, name, created_at,
		        (SELECT COUNT(*) FROM group_members m WHERE m.group_id = groups.id),
		        (SELECT COUNT(*) FROM group_models gm WHERE gm.group_id = groups.id)
		 FROM groups WHERE id = ?`, id).
		Scan(&g.ID, &g.Name, &g.CreatedAt, &g.MemberCount, &g.ModelCount)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	detail := &GroupDetail{Group: g, Members: []string{}, Models: []string{}}
	mrows, err := s.db.Query(`SELECT user_id FROM group_members WHERE group_id = ?`, id)
	if err != nil {
		return nil, err
	}
	for mrows.Next() {
		var uid string
		if err := mrows.Scan(&uid); err != nil {
			mrows.Close()
			return nil, err
		}
		detail.Members = append(detail.Members, uid)
	}
	mrows.Close()
	prows, err := s.db.Query(`SELECT pattern FROM group_models WHERE group_id = ? ORDER BY pattern`, id)
	if err != nil {
		return nil, err
	}
	for prows.Next() {
		var p string
		if err := prows.Scan(&p); err != nil {
			prows.Close()
			return nil, err
		}
		detail.Models = append(detail.Models, p)
	}
	return detail, prows.Err()
}

func (s *Store) CreateGroup(name string) (*Group, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("Name fehlt")
	}
	g := &Group{ID: newID(), Name: strings.TrimSpace(name), CreatedAt: now()}
	if _, err := s.db.Exec(`INSERT INTO groups (id, name, created_at) VALUES (?, ?, ?)`,
		g.ID, g.Name, g.CreatedAt); err != nil {
		return nil, err
	}
	return g, nil
}

func (s *Store) UpdateGroupName(id, name string) (*GroupDetail, error) {
	if strings.TrimSpace(name) == "" {
		return nil, errors.New("Name fehlt")
	}
	res, err := s.db.Exec(`UPDATE groups SET name = ? WHERE id = ?`, strings.TrimSpace(name), id)
	if err != nil {
		return nil, err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return nil, ErrNotFound
	}
	return s.GetGroup(id)
}

func (s *Store) DeleteGroup(id string) error {
	res, err := s.db.Exec(`DELETE FROM groups WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetGroupMembers ersetzt die Mitgliederliste einer Gruppe.
func (s *Store) SetGroupMembers(id string, userIDs []string) error {
	if _, err := s.GetGroup(id); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM group_members WHERE group_id = ?`, id); err != nil {
		return err
	}
	for _, uid := range userIDs {
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO group_members (group_id, user_id) VALUES (?, ?)`, id, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// SetGroupModels ersetzt die Modell-Freischalten einer Gruppe (Muster mit
// optional suffix-*; leer = alle Modelle frei).
func (s *Store) SetGroupModels(id string, patterns []string) error {
	if _, err := s.GetGroup(id); err != nil {
		return err
	}
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM group_models WHERE group_id = ?`, id); err != nil {
		return err
	}
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		if _, err := tx.Exec(
			`INSERT OR IGNORE INTO group_models (group_id, pattern) VALUES (?, ?)`, id, p); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// UserAllowedModel prüft, ob ein Nutzer ein Modell nutzen darf. Nutzer ohne
// Gruppe: alles frei. Sonst union über die Gruppen; eine Gruppe ohne
// Model-Einträge schaltet alles frei.
func (s *Store) UserAllowedModel(userID, model string) (bool, error) {
	var groupCount int
	if err := s.db.QueryRow(
		`SELECT COUNT(*) FROM group_members WHERE user_id = ?`, userID).Scan(&groupCount); err != nil {
		return false, err
	}
	if groupCount == 0 {
		return true, nil
	}
	rows, err := s.db.Query(
		`SELECT m.group_id FROM group_members m WHERE m.user_id = ?`, userID)
	if err != nil {
		return false, err
	}
	defer rows.Close()
	var groupIDs []string
	for rows.Next() {
		var gid string
		if err := rows.Scan(&gid); err != nil {
			return false, err
		}
		groupIDs = append(groupIDs, gid)
	}
	if err := rows.Err(); err != nil {
		return false, err
	}
	for _, gid := range groupIDs {
		prows, err := s.db.Query(`SELECT pattern FROM group_models WHERE group_id = ?`, gid)
		if err != nil {
			return false, err
		}
		var patterns []string
		for prows.Next() {
			var p string
			if err := prows.Scan(&p); err != nil {
				prows.Close()
				return false, err
			}
			patterns = append(patterns, p)
		}
		prows.Close()
		if len(patterns) == 0 {
			return true, nil
		}
		for _, p := range patterns {
			if MatchModelPattern(p, model) {
				return true, nil
			}
		}
	}
	return false, nil
}

// MatchModelPattern prüft ein Modell gegen ein Freischalte-Muster: exakt
// oder mit Platz-Suffix "präfix*".
func MatchModelPattern(pattern, model string) bool {
	if pattern == "" || pattern == "*" {
		return true
	}
	if strings.HasSuffix(pattern, "*") {
		return strings.HasPrefix(model, strings.TrimSuffix(pattern, "*"))
	}
	return pattern == model
}
