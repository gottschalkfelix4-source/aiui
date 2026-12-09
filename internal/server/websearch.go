package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type webSearchResult struct {
	Title   string `json:"title"`
	URL     string `json:"url"`
	Content string `json:"content"`
}

// webSearchURL liefert die konfigurierte SearxNG-Basis-URL; leer = Websuche
// ist auf der Instanz deaktiviert.
func (s *Server) webSearchURL() string {
	u, _ := s.st.GetSetting("webSearchUrl", "")
	return strings.TrimSpace(u)
}

// performWebSearch fragt eine SearxNG-Instanz (JSON-API) ab und liefert die
// Top-Treffer für die Frage.
func (s *Server) performWebSearch(ctx context.Context, query string) ([]webSearchResult, error) {
	base := strings.TrimRight(s.webSearchURL(), "/")
	if base == "" {
		return nil, errors.New("Websuche nicht konfiguriert")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		base+"/search?q="+url.QueryEscape(query)+"&format=json", nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("Websuche: Unerwartete Antwort")
	}
	var out struct {
		Results []webSearchResult `json:"results"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}
	if len(out.Results) > 5 {
		out.Results = out.Results[:5]
	}
	return out.Results, nil
}
