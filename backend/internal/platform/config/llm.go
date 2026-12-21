package config

import (
	"fmt"
	"github.com/kelseyhightower/envconfig"
	"time"
)

// LLM is the OpenRouter setup. Everything is optional at start: without a key or a model the app runs
// and says so where the model would be used. Models are never hard-coded.
type LLM struct {
	APIKey          string        `envconfig:"OPENROUTER_API_KEY"`
	BaseURL         string        `envconfig:"OPENROUTER_BASE_URL" default:"https://openrouter.ai/api/v1"`
	ModelChat       string        `envconfig:"LLM_MODEL_CHAT"`
	MaxOutputTokens int           `envconfig:"LLM_MAX_OUTPUT_TOKENS" default:"16000"`
	Timeout         time.Duration `envconfig:"LLM_TIMEOUT" default:"5m"`
}

// Storage is MinIO, where journal chart images are kept.
type Storage struct {
	Endpoint  string `envconfig:"MINIO_ENDPOINT" default:"localhost:9000"`
	AccessKey string `envconfig:"MINIO_ACCESS_KEY"`
	SecretKey string `envconfig:"MINIO_SECRET_KEY"`
	UseSSL    bool   `envconfig:"MINIO_USE_SSL" default:"false"`
}

// Insight limits the style-based AI reading per client IP; it costs money per call. The chart pictures of
// saved readings go to their own private bucket.
type Insight struct {
	InsightBucket  string        `envconfig:"INSIGHT_BUCKET" default:"insight-charts"`
	InsightRateMax int           `envconfig:"INSIGHT_RATE_LIMIT" default:"10"`
	InsightRateWin time.Duration `envconfig:"INSIGHT_RATE_WINDOW" default:"1m"`
}

func (i Insight) validate() error {
	if i.InsightBucket == "" {
		return fmt.Errorf("INSIGHT_BUCKET must not be empty")
	}
	if i.InsightRateMax < 1 {
		return fmt.Errorf("INSIGHT_RATE_LIMIT must be at least 1")
	}
	return nil
}

// LoadLLM reads only the LLM variables, for tools that do not need the rest of the API config.
func LoadLLM() (LLM, error) {
	var l LLM
	if err := envconfig.Process("", &l); err != nil {
		return l, fmt.Errorf("load llm config: %w", err)
	}
	return l, nil
}
