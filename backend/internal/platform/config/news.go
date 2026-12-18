package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

// News is the news feature: TinyFish Search finds recent articles about a symbol, TinyFish Fetch reads
// the top ones for an AI summary. Without TINYFISH_API_KEY the app runs and the news panel says it is
// not configured. Limits default below the Hobby plan (Search 30/min, Fetch 150 URLs/min).
type News struct {
	TinyFishAPIKey    string        `envconfig:"TINYFISH_API_KEY"`
	TinyFishSearchURL string        `envconfig:"TINYFISH_SEARCH_URL" default:"https://api.search.tinyfish.ai"`
	TinyFishFetchURL  string        `envconfig:"TINYFISH_FETCH_URL" default:"https://api.fetch.tinyfish.ai"`
	TinyFishTimeout   time.Duration `envconfig:"TINYFISH_TIMEOUT" default:"60s"`
	TinyFishRetries   int           `envconfig:"TINYFISH_MAX_RETRIES" default:"2"`
	// Shared outbound budget per minute, for every API instance together (Redis counter).
	TinyFishSearchPerMin int `envconfig:"TINYFISH_SEARCH_PER_MINUTE" default:"20"`
	TinyFishFetchPerMin  int `envconfig:"TINYFISH_FETCH_URLS_PER_MINUTE" default:"100"`

	// Sites searched, comma separated; empty searches every site.
	NewsDomains []string `envconfig:"NEWS_DOMAINS" default:"cafef.vn,vietstock.vn,vnexpress.net,tinnhanhchungkhoan.vn,vneconomy.vn,nguoiquansat.vn,baodautu.vn,vietnambiz.vn,thanhnien.vn,tuoitre.vn"`
	// Sites with a search of their own on top of NEWS_DOMAINS (one more search per cold symbol), so a
	// source the user wants is never crowded out. Empty turns it off.
	NewsDedicatedDomains []string      `envconfig:"NEWS_DEDICATED_DOMAINS" default:"dnse.com.vn"`
	NewsLookback         time.Duration `envconfig:"NEWS_LOOKBACK" default:"720h"`
	NewsMaxResults       int           `envconfig:"NEWS_MAX_RESULTS" default:"10"`
	NewsFetchCount       int           `envconfig:"NEWS_FETCH_COUNT" default:"5"`
	NewsCacheTTL         time.Duration `envconfig:"NEWS_CACHE_TTL" default:"60m"`
	// How long stored news is kept (cleanup runs at API start and daily); 0 keeps it forever.
	NewsContentRetention time.Duration `envconfig:"NEWS_CONTENT_RETENTION" default:"168h"`
	NewsArticleRetention time.Duration `envconfig:"NEWS_ARTICLE_RETENTION" default:"2160h"`
	NewsSummaryRetention time.Duration `envconfig:"NEWS_SUMMARY_RETENTION" default:"8760h"`
	// Per signed-in user.
	NewsRateMax        int           `envconfig:"NEWS_RATE_LIMIT" default:"30"`
	NewsSummaryRateMax int           `envconfig:"NEWS_SUMMARY_RATE_LIMIT" default:"5"`
	NewsRateWin        time.Duration `envconfig:"NEWS_RATE_WINDOW" default:"1m"`
}

func (n News) validate() error {
	for name, u := range map[string]string{"TINYFISH_SEARCH_URL": n.TinyFishSearchURL, "TINYFISH_FETCH_URL": n.TinyFishFetchURL} {
		p, err := url.Parse(u)
		if err != nil || p.Scheme != "https" || p.Host == "" {
			return fmt.Errorf("%s must be an https URL", name)
		}
	}
	if n.NewsMaxResults < 1 || n.NewsMaxResults > 10 {
		return fmt.Errorf("NEWS_MAX_RESULTS must be 1-10 (one search page)")
	}
	if n.NewsFetchCount < 1 || n.NewsFetchCount > 10 {
		return fmt.Errorf("NEWS_FETCH_COUNT must be 1-10 (one fetch request)")
	}
	if n.NewsLookback < time.Hour {
		return fmt.Errorf("NEWS_LOOKBACK must be at least 1h")
	}
	for name, d := range map[string]time.Duration{"NEWS_CONTENT_RETENTION": n.NewsContentRetention,
		"NEWS_ARTICLE_RETENTION": n.NewsArticleRetention, "NEWS_SUMMARY_RETENTION": n.NewsSummaryRetention} {
		if d != 0 && d < 24*time.Hour {
			return fmt.Errorf("%s must be 0 (keep forever) or at least 24h", name)
		}
	}
	if n.NewsCacheTTL < time.Minute {
		return fmt.Errorf("NEWS_CACHE_TTL must be at least 1m")
	}
	if n.TinyFishRetries < 0 || n.TinyFishRetries > 5 {
		return fmt.Errorf("TINYFISH_MAX_RETRIES must be 0-5")
	}
	if n.TinyFishSearchPerMin < 1 || n.TinyFishFetchPerMin < 1 || n.NewsRateMax < 1 || n.NewsSummaryRateMax < 1 {
		return fmt.Errorf("TINYFISH_*_PER_MINUTE and NEWS_*RATE_LIMIT must be at least 1")
	}
	if len(strings.Join(n.NewsDedicatedDomains, ",")) > 300 {
		return fmt.Errorf("NEWS_DEDICATED_DOMAINS must be at most 300 characters")
	}
	if len(strings.Join(n.NewsDomains, ",")) > 1000 {
		return fmt.Errorf("NEWS_DOMAINS must be at most 1000 characters")
	}
	return nil
}
