// Package openrouter calls OpenRouter's Chat Completions API for the features that have the chat model
// write text. Model and key come from config; nothing here names a model.
package openrouter

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Config is read from env by the platform config package.
type Config struct {
	APIKey          string
	BaseURL         string // https://openrouter.ai/api/v1
	ModelChat       string // LLM_MODEL_CHAT
	MaxOutputTokens int
	Timeout         time.Duration
}

var (
	ErrNotConfigured = errors.New("openrouter: not configured")
	ErrFailed        = errors.New("openrouter: request failed")
)

// Reply is the model's text and what it cost.
type Reply struct {
	Text             string
	Model            string
	PromptTokens     int
	CompletionTokens int
	CostUSD          float64
}

// ValidateBaseURL refuses anything but HTTPS: the API key travels in the Authorization header.
func ValidateBaseURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("OPENROUTER_BASE_URL must be an https URL")
	}
	return nil
}

// Client is the chat model.
type Client struct {
	cfg  Config
	http *http.Client
}

// New returns a client. A missing key or model is not an error: Configured reports false instead, so the
// app still runs.
func New(cfg Config) *Client {
	return &Client{cfg: cfg, http: &http.Client{Timeout: cfg.Timeout}}
}

// Configured reports whether a key and a chat model are set.
func (c *Client) Configured() bool { return c.cfg.APIKey != "" && c.cfg.ModelChat != "" }

// completion is the part of the Chat Completions response we use.
type completion struct {
	Model   string `json:"model"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content string `json:"content"`
		} `json:"message"`
	} `json:"choices"`
	Usage struct {
		PromptTokens     int     `json:"prompt_tokens"`
		CompletionTokens int     `json:"completion_tokens"`
		Cost             float64 `json:"cost"`
	} `json:"usage"`
	Error *struct {
		Code    any    `json:"code"`
		Message string `json:"message"`
		// Metadata.Raw is the provider's own error; OpenRouter's message is only "Provider returned error".
		Metadata struct {
			Raw any `json:"raw"`
		} `json:"metadata"`
	} `json:"error"`
}

// maxResponse bounds what we read back.
const maxResponse = 16 << 20

// Complete sends one request. Errors wrap ErrFailed and never contain the prompt or the key: only the
// HTTP status and the provider's own error message.
func (c *Client) Complete(ctx context.Context, system, user string) (Reply, error) {
	if !c.Configured() {
		return Reply{}, ErrNotConfigured
	}
	payload, err := json.Marshal(map[string]any{
		"model": c.cfg.ModelChat,
		"messages": []any{
			map[string]any{"role": "system", "content": system},
			map[string]any{"role": "user", "content": user},
		},
		// Only a ceiling: tokens are billed as used. Vietnamese text costs more tokens than English and
		// some models count their reasoning too, so a low fixed cap (2000, then 4000) cut answers off.
		"max_tokens": c.cfg.MaxOutputTokens,
		"stream":     false,
	})
	if err != nil {
		return Reply{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.cfg.BaseURL, "/")+"/chat/completions", bytes.NewReader(payload))
	if err != nil {
		return Reply{}, err
	}
	req.Header.Set("Authorization", "Bearer "+c.cfg.APIKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			err = ue.Err // drops the URL; the request carried the key in a header only
		}
		return Reply{}, fmt.Errorf("%w: %v", ErrFailed, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse))
	if err != nil {
		return Reply{}, fmt.Errorf("%w: read response", ErrFailed)
	}
	var out completion
	_ = json.Unmarshal(raw, &out)

	res := Reply{Model: out.Model, PromptTokens: out.Usage.PromptTokens,
		CompletionTokens: out.Usage.CompletionTokens, CostUSD: out.Usage.Cost}
	if res.Model == "" {
		res.Model = c.cfg.ModelChat
	}
	if resp.StatusCode != http.StatusOK || out.Error != nil {
		return res, statusError(resp.StatusCode, out)
	}
	if len(out.Choices) == 0 {
		return res, fmt.Errorf("%w: no choices", ErrFailed)
	}
	if out.Choices[0].FinishReason == "length" {
		return res, fmt.Errorf("%w: output truncated", ErrFailed)
	}
	res.Text = out.Choices[0].Message.Content
	if strings.TrimSpace(res.Text) == "" {
		return res, fmt.Errorf("%w: empty content", ErrFailed)
	}
	return res, nil
}

func statusError(status int, out completion) error {
	code, msg := status, ""
	if out.Error != nil {
		msg = out.Error.Message
		if n, ok := out.Error.Code.(float64); ok && status == http.StatusOK {
			code = int(n)
		}
		if out.Error.Metadata.Raw != nil {
			msg = fmt.Sprintf("%s: %v", msg, out.Error.Metadata.Raw)
		}
	}
	if len(msg) > 300 {
		msg = msg[:300]
	}
	return fmt.Errorf("%w: status %d: %s", ErrFailed, code, msg)
}
