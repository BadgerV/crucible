package openai

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/crucible/crucible/internal/ai/proxy"
)

// BaseURLs maps provider names to their API base URLs.
var BaseURLs = map[string]string{
	"openai":     "https://api.openai.com/v1/chat/completions",
	"deepseek":   "https://api.deepseek.com/v1/chat/completions",
	"groq":       "https://api.groq.com/openai/v1/chat/completions",
	"openrouter": "https://openrouter.ai/api/v1/chat/completions",
}

// Client calls any OpenAI-compatible API endpoint.
type Client struct {
	httpClient *http.Client
}

func New() *Client {
	return &Client{httpClient: &http.Client{Timeout: 35 * time.Second}}
}

func (c *Client) Complete(ctx context.Context, cfg proxy.ProviderConfig, req proxy.CompletionRequest) (*proxy.CompletionResponse, error) {
	baseURL, ok := BaseURLs[cfg.Provider]
	if !ok {
		return nil, fmt.Errorf("openai_compat: unknown provider %q", cfg.Provider)
	}

	type chatMsg struct {
		Role    string `json:"role"`
		Content string `json:"content"`
	}
	type requestBody struct {
		Model       string    `json:"model"`
		MaxTokens   int       `json:"max_tokens"`
		Temperature float64   `json:"temperature"`
		Messages    []chatMsg `json:"messages"`
	}

	msgs := []chatMsg{}
	if req.System != "" {
		msgs = append(msgs, chatMsg{Role: "system", Content: req.System})
	}
	for _, m := range req.Messages {
		msgs = append(msgs, chatMsg{Role: m.Role, Content: m.Content})
	}

	body := requestBody{
		Model:       cfg.Model,
		MaxTokens:   req.MaxTokens,
		Temperature: req.Temperature,
		Messages:    msgs,
	}

	bodyJSON, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("openai_compat: marshal: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL, bytes.NewReader(bodyJSON))
	if err != nil {
		return nil, fmt.Errorf("openai_compat: create request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+cfg.APIKey)

	resp, err := c.httpClient.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("openai_compat: http call: %w", err)
	}
	defer resp.Body.Close()

	respBytes, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("openai_compat: API error %d: %s", resp.StatusCode, string(respBytes))
	}

	type responseBody struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
		Model string `json:"model"`
		Usage struct {
			PromptTokens     int `json:"prompt_tokens"`
			CompletionTokens int `json:"completion_tokens"`
		} `json:"usage"`
	}

	var result responseBody
	if err := json.Unmarshal(respBytes, &result); err != nil {
		return nil, fmt.Errorf("openai_compat: parse response: %w", err)
	}

	if len(result.Choices) == 0 {
		return nil, fmt.Errorf("openai_compat: no choices in response")
	}

	return &proxy.CompletionResponse{
		Content:      result.Choices[0].Message.Content,
		Model:        result.Model,
		InputTokens:  result.Usage.PromptTokens,
		OutputTokens: result.Usage.CompletionTokens,
	}, nil
}
