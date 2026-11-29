package agent

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client minimal pour l'API Messages d'Anthropic (sans dépendance externe).
type Client struct {
	APIKey    string
	Model     string
	MaxTokens int
	BaseURL   string // défaut https://api.anthropic.com
	HTTP      *http.Client
}

type message struct {
	Role    string `json:"role"`
	Content any    `json:"content"`
}

type request struct {
	Model      string           `json:"model"`
	MaxTokens  int              `json:"max_tokens"`
	System     []map[string]any `json:"system,omitempty"`
	Messages   []message        `json:"messages"`
	Tools      []map[string]any `json:"tools,omitempty"`
	ToolChoice map[string]any   `json:"tool_choice,omitempty"`
}

type block struct {
	Type  string          `json:"type"`
	Text  string          `json:"text,omitempty"`
	ID    string          `json:"id,omitempty"`
	Name  string          `json:"name,omitempty"`
	Input json.RawMessage `json:"input,omitempty"`
}

type response struct {
	Content    []json.RawMessage `json:"content"`
	StopReason string            `json:"stop_reason"`
	Usage      struct {
		InputTokens          int `json:"input_tokens"`
		OutputTokens         int `json:"output_tokens"`
		CacheReadInputTokens int `json:"cache_read_input_tokens"`
	} `json:"usage"`
	Error *struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

func (c *Client) create(ctx context.Context, req request) (*response, error) {
	if c.HTTP == nil {
		c.HTTP = &http.Client{Timeout: 5 * time.Minute}
	}
	base := c.BaseURL
	if base == "" {
		base = "https://api.anthropic.com"
	}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}
	var lastErr error
	for attempt := 0; attempt < 4; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt*attempt*2) * time.Second):
			}
		}
		hr, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/v1/messages", bytes.NewReader(body))
		if err != nil {
			return nil, err
		}
		hr.Header.Set("x-api-key", c.APIKey)
		hr.Header.Set("anthropic-version", "2023-06-01")
		hr.Header.Set("content-type", "application/json")
		resp, err := c.HTTP.Do(hr)
		if err != nil {
			lastErr = fmt.Errorf("connexion à l'API impossible : %w", err)
			continue
		}
		data, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		var r response
		_ = json.Unmarshal(data, &r)
		if resp.StatusCode == 429 || resp.StatusCode == 529 || resp.StatusCode >= 500 {
			lastErr = fmt.Errorf("API surchargée ou indisponible (HTTP %d)", resp.StatusCode)
			continue
		}
		if resp.StatusCode != 200 {
			msg := string(data)
			if r.Error != nil {
				msg = r.Error.Message
			}
			return nil, fmt.Errorf("erreur API (HTTP %d) : %s", resp.StatusCode, msg)
		}
		return &r, nil
	}
	return nil, lastErr
}
