package service

import (
	"news-system/internal/db"
	"news-system/internal/llm"
)

type NewsService struct {
	Q   *db.Queries
	LLM *llm.LLMClient
}

func NewNewsService(q *db.Queries) *NewsService {
	return &NewsService{
		Q:   q,
		LLM: llm.NewClient(),
	}
}
