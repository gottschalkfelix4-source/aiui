package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// Provider describes one OpenAI-compatible backend (Ollama, vLLM, LM Studio,
// llama.cpp, OpenRouter, ...).
type Provider struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	BaseURL string `json:"baseURL"`
	APIKey  string `json:"apiKey"`
}

type Config struct {
	Port      string
	DataDir   string
	Password  string
	Providers []Provider
}

// Load reads configuration from environment variables.
//
//	AIUI_PROVIDERS  JSON array of Provider objects; when empty a single
//	                "default" provider is built from AIUI_BASE_URL/AIUI_API_KEY.
//	AIUI_PASSWORD   optional; enables login when non-empty.
//	PORT            listen port (default 8080).
//	AIUI_DATA_DIR   directory for the SQLite database (default ./data).
func Load() (Config, error) {
	cfg := Config{
		Port:     envOr("PORT", "8080"),
		DataDir:  envOr("AIUI_DATA_DIR", "data"),
		Password: os.Getenv("AIUI_PASSWORD"),
	}

	if raw := os.Getenv("AIUI_PROVIDERS"); strings.TrimSpace(raw) != "" {
		if err := json.Unmarshal([]byte(raw), &cfg.Providers); err != nil {
			return cfg, fmt.Errorf("AIUI_PROVIDERS ist kein gültiges JSON: %w", err)
		}
	}
	if len(cfg.Providers) == 0 {
		if base := os.Getenv("AIUI_BASE_URL"); base != "" {
			cfg.Providers = []Provider{{
				ID:      "default",
				Name:    "Default",
				BaseURL: base,
				APIKey:  os.Getenv("AIUI_API_KEY"),
			}}
		}
	}
	for i := range cfg.Providers {
		p := &cfg.Providers[i]
		if p.ID == "" {
			p.ID = fmt.Sprintf("provider-%d", i+1)
		}
		if p.Name == "" {
			p.Name = p.ID
		}
		p.BaseURL = strings.TrimRight(p.BaseURL, "/")
	}
	return cfg, nil
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
