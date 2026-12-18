package bootstrap

import (
	"fmt"

	"stock-analysis/backend/internal/platform/config"
	"stock-analysis/backend/internal/platform/openrouter"
)

// newChatClient is the one chat client the AI features share.
func newChatClient(llm config.LLM) (*openrouter.Client, error) {
	if err := openrouter.ValidateBaseURL(llm.BaseURL); err != nil {
		return nil, err
	}
	if llm.MaxOutputTokens < 1000 {
		return nil, fmt.Errorf("LLM_MAX_OUTPUT_TOKENS must be at least 1000")
	}
	return openrouter.New(openrouter.Config{
		APIKey: llm.APIKey, BaseURL: llm.BaseURL, ModelChat: llm.ModelChat,
		MaxOutputTokens: llm.MaxOutputTokens, Timeout: llm.Timeout,
	}), nil
}
