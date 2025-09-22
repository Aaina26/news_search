package handler

import (
	"encoding/json"
	"net/http"
	"news-system/internal/db"
	"news-system/internal/llm"
	"news-system/internal/service"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

type Handler struct {
	svc *service.NewsService
	llm *llm.LLMClient
}

func NewHandler(svc *service.NewsService) *Handler {
	return &Handler{
		svc: svc,
		llm: llm.NewClient(),
	}
}

// --- Helpers to populate LLM summaries ---

func populateNewsLLMSummaries(articles []db.NewsArticle, llmClient *llm.LLMClient) []db.NewsArticle {
	for i, article := range articles {
		if article.LlmSummary.String == "" {
			summary, err := llmClient.SummarizeArticle(article.Title, article.Description)
			if err == nil && summary != "" {
				articles[i].LlmSummary.String = summary
				articles[i].LlmSummary.Valid = true
			}
		}
	}
	return articles
}

func populateTrendingLLMSummaries(articles []db.TrendingByLocationRow, llmClient *llm.LLMClient) []db.TrendingByLocationRow {
	for i, article := range articles {
		if article.LlmSummary.String == "" {
			summary, err := llmClient.SummarizeArticle(article.Title, article.Description)
			if err == nil && summary != "" {
				articles[i].LlmSummary.String = summary
				articles[i].LlmSummary.Valid = true
			}
		}
	}
	return articles
}

// --- Handlers ---

func (h *Handler) AddArticles(w http.ResponseWriter, r *http.Request) {
	var req []db.InsertArticleParams
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}
	ctx := r.Context()
	for _, article := range req {
		if article.LlmSummary.String == "" {
			summary, _ := h.llm.SummarizeArticle(article.Title, article.Description)
			article.LlmSummary.String = summary
			article.LlmSummary.Valid = true
		}
		if err := h.svc.Q.InsertArticle(ctx, article); err != nil {
			http.Error(w, "failed to insert article: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}
	h.writeJSON(w, map[string]any{"status": "success", "count": len(req)})
}

func (h *Handler) GetByCategory(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	catsParam := r.URL.Query().Get("category")
	if catsParam == "" {
		http.Error(w, "category query param required", http.StatusBadRequest)
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}
	articles, err := h.svc.Q.GetByCategory(ctx, db.GetByCategoryParams{
		StringToArray: catsParam,
		Limit:         int32(limit),
	})
	if err != nil {
		http.Error(w, "failed to fetch articles: "+err.Error(), http.StatusInternalServerError)
		return
	}
	articles = populateNewsLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

func (h *Handler) GetByScore(w http.ResponseWriter, r *http.Request) {
	score, _ := strconv.ParseFloat(r.URL.Query().Get("score"), 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}
	ctx := r.Context()
	articles, err := h.svc.Q.GetByScore(ctx, db.GetByScoreParams{RelevanceScore: score, Limit: int32(limit)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	articles = populateNewsLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

func (h *Handler) GetBySource(w http.ResponseWriter, r *http.Request) {
	source := r.URL.Query().Get("source")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}
	ctx := r.Context()
	articles, err := h.svc.Q.GetBySource(ctx, db.GetBySourceParams{SourceName: source, Limit: int32(limit)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	articles = populateNewsLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

func (h *Handler) SearchArticles(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("query")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}
	ctx := r.Context()
	articles, err := h.svc.Q.SearchArticles(ctx, db.SearchArticlesParams{PlaintoTsquery: query, Limit: int32(limit)})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	articles = populateNewsLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

func (h *Handler) NearbyArticles(w http.ResponseWriter, r *http.Request) {
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, _ := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	radius, _ := strconv.ParseFloat(r.URL.Query().Get("radius"), 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}
	ctx := r.Context()
	articles, err := h.svc.Q.NearbyWithinRadius(ctx, db.NearbyWithinRadiusParams{
		Latitude: lat, Longitude: lon, Latitude_2: radius, Limit: int32(limit),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	articles = populateNewsLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

func (h *Handler) TrendingArticles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	lat, _ := strconv.ParseFloat(r.URL.Query().Get("lat"), 64)
	lon, _ := strconv.ParseFloat(r.URL.Query().Get("lon"), 64)
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit == 0 {
		limit = 5
	}

	decayLambda := os.Getenv("TRENDING_DECAY_LAMBDA")
	lookbackStr := os.Getenv("TRENDING_LOOKBACK")
	lookbackHours, err := strconv.Atoi(lookbackStr)
	if err != nil {
		lookbackHours = 24
	}

	interval := pgtype.Interval{
		Microseconds: int64(lookbackHours) * int64(time.Hour) / int64(time.Microsecond),
		Valid:        true,
	}

	articles, err := h.svc.Q.TrendingByLocation(ctx, db.TrendingByLocationParams{
		UserLat: lat,
		UserLon: lon,
		Limit:   int32(limit),
		Column4: decayLambda,
		Column5: interval,
	})
	if err != nil {
		http.Error(w, "failed to fetch trending articles: "+err.Error(), http.StatusInternalServerError)
		return
	}

	articles = populateTrendingLLMSummaries(articles, h.llm)
	h.writeJSON(w, articles)
}

// --- JSON helper ---

func (h *Handler) writeJSON(w http.ResponseWriter, data any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{"articles": data})
}
