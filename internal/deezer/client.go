// Package deezer implementa un cliente mínimo para la API pública de Deezer.
package deezer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	defaultBaseURL = "https://api.deezer.com"
	defaultUA      = "dezz/1.0"
	maxBodyBytes   = 4 << 20 // 4 MiB
)

// Artist es el artista de una pista.
type Artist struct {
	Name string `json:"name"`
}

// Album es el álbum de una pista.
type Album struct {
	Title string `json:"title"`
}

// Track es una pista devuelta por la búsqueda de Deezer.
type Track struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	Duration int    `json:"duration"`
	Rank     int64  `json:"rank"`
	Link     string `json:"link"`
	Artist   Artist `json:"artist"`
	Album    Album  `json:"album"`
}

// APIError representa el payload de error que Deezer devuelve a veces con HTTP 200.
type APIError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func (e *APIError) Error() string {
	if e.Message != "" {
		return "deezer: " + e.Message
	}
	return "deezer: error desconocido"
}

// Client consulta la API de Deezer.
type Client struct {
	BaseURL    string
	HTTPClient *http.Client
	UserAgent  string
}

// New devuelve un cliente con valores por defecto razonables.
func New() *Client {
	return &Client{
		BaseURL:    defaultBaseURL,
		HTTPClient: &http.Client{Timeout: 12 * time.Second},
		UserAgent:  defaultUA,
	}
}

type searchResponse struct {
	Data  []Track   `json:"data"`
	Total int       `json:"total"`
	Error *APIError `json:"error"`
}

// Search busca pistas por texto. limit <= 0 usa el valor por defecto de la API.
func (c *Client) Search(ctx context.Context, query string, limit int) ([]Track, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("término de búsqueda vacío")
	}

	params := url.Values{}
	params.Set("q", query)
	if limit > 0 {
		params.Set("limit", strconv.Itoa(limit))
	}

	base := c.BaseURL
	if base == "" {
		base = defaultBaseURL
	}
	endpoint := strings.TrimRight(base, "/") + "/search?" + params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("creando petición: %w", err)
	}
	if ua := c.UserAgent; ua != "" {
		req.Header.Set("User-Agent", ua)
	}

	hc := c.HTTPClient
	if hc == nil {
		hc = http.DefaultClient
	}

	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("conectando con deezer: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return nil, fmt.Errorf("leyendo respuesta: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("deezer respondió %s", resp.Status)
	}

	var parsed searchResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("respuesta inválida de deezer: %w", err)
	}
	if parsed.Error != nil {
		return nil, parsed.Error
	}

	return parsed.Data, nil
}
