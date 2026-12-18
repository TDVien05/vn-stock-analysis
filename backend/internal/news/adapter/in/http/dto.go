package http

import (
	"time"

	"stock-analysis/backend/internal/news/domain"
)

// articleDTO is what a client sees of an article: title, source, date, snippet and the link. The page
// text read for the summary is never sent.
type articleDTO struct {
	URL         string     `json:"url"`
	Title       string     `json:"title"`
	Snippet     string     `json:"snippet"`
	Source      string     `json:"source"`
	PublishedAt *time.Time `json:"publishedAt"`
	DateText    string     `json:"dateText,omitempty"`
}

func toArticles(list []domain.Article) []articleDTO {
	out := make([]articleDTO, len(list))
	for i, a := range list {
		out[i] = articleDTO{URL: a.URL, Title: a.Title, Snippet: a.Snippet, Source: a.Source, PublishedAt: a.PublishedAt, DateText: a.DateText}
	}
	return out
}

type digestDTO struct {
	Symbol    string       `json:"symbol"`
	Articles  []articleDTO `json:"articles"`
	FetchedAt time.Time    `json:"fetchedAt"`
}

type summaryDTO struct {
	Symbol      string    `json:"symbol"`
	Locale      string    `json:"locale"`
	Text        string    `json:"text"`
	Model       string    `json:"model"`
	GeneratedAt time.Time `json:"generatedAt"`
	// Sources are the articles the text cites as [1], [2]... in this order.
	Sources []articleDTO `json:"sources"`
}
