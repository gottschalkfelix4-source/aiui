package store

import (
	"database/sql"
	"errors"
)

// CustomModel ist ein vom Admin gepflegter Modelleintrag (wie die eigenen
// Modelle bei Open WebUI): Er macht eine Modell-ID mit Anzeigename in der
// UI auswählbar, auch wenn der Provider sie nicht listet, oder benennt ein
// gelistetes Modell um.
type CustomModel struct {
	ID           string `json:"id"`
	ProviderID   string `json:"providerId"`
	ProviderName string `json:"providerName"`
	ModelID      string `json:"modelId"`
	Name         string `json:"name"`
	CreatedAt    int64  `json:"createdAt"`
}

const customModelSelect = `SELECT cm.id, cm.provider_id, COALESCE(p.name, ''), cm.model_id, cm.name, cm.created_at
	FROM custom_models cm LEFT JOIN providers p ON p.id = cm.provider_id`

func (s *Store) ListCustomModels() ([]CustomModel, error) {
	rows, err := s.db.Query(customModelSelect + ` ORDER BY cm.created_at, cm.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CustomModel
	for rows.Next() {
		var cm CustomModel
		if err := rows.Scan(&cm.ID, &cm.ProviderID, &cm.ProviderName, &cm.ModelID, &cm.Name, &cm.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, cm)
	}
	return out, rows.Err()
}

func (s *Store) GetCustomModel(id string) (*CustomModel, error) {
	var cm CustomModel
	err := s.db.QueryRow(customModelSelect+` WHERE cm.id = ?`, id).
		Scan(&cm.ID, &cm.ProviderID, &cm.ProviderName, &cm.ModelID, &cm.Name, &cm.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &cm, nil
}

func (s *Store) CreateCustomModel(providerID, modelID, name string) (*CustomModel, error) {
	cm := &CustomModel{
		ID:         newID(),
		ProviderID: providerID,
		ModelID:    modelID,
		Name:       name,
		CreatedAt:  now(),
	}
	_, err := s.db.Exec(
		`INSERT INTO custom_models (id, provider_id, model_id, name, created_at) VALUES (?, ?, ?, ?, ?)`,
		cm.ID, cm.ProviderID, cm.ModelID, cm.Name, cm.CreatedAt)
	if err != nil {
		return nil, err
	}
	return s.GetCustomModel(cm.ID)
}

// UpdateCustomModel ändert die angegebenen Felder (nil = unverändert).
func (s *Store) UpdateCustomModel(id string, providerID, modelID, name *string) (*CustomModel, error) {
	cm, err := s.GetCustomModel(id)
	if err != nil {
		return nil, err
	}
	if providerID != nil {
		cm.ProviderID = *providerID
	}
	if modelID != nil {
		cm.ModelID = *modelID
	}
	if name != nil {
		cm.Name = *name
	}
	if _, err := s.db.Exec(
		`UPDATE custom_models SET provider_id=?, model_id=?, name=? WHERE id=?`,
		cm.ProviderID, cm.ModelID, cm.Name, id); err != nil {
		return nil, err
	}
	return s.GetCustomModel(id)
}

func (s *Store) DeleteCustomModel(id string) error {
	res, err := s.db.Exec(`DELETE FROM custom_models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}
