package router

import (
	"net/http"
	"news-system/internal/handler"
)

func Setup(h *handler.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/articles", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.AddArticles(w, r)
			return
		}
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	})
	mux.HandleFunc("/articles/category", h.GetByCategory)
	mux.HandleFunc("/articles/score", h.GetByScore)
	mux.HandleFunc("/articles/source", h.GetBySource)
	mux.HandleFunc("/articles/search", h.SearchArticles)
	mux.HandleFunc("/articles/nearby", h.NearbyArticles)
	mux.HandleFunc("/articles/trending", h.TrendingArticles)
	return mux
}
