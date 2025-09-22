package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"news-system/internal/db"
	"news-system/internal/handler"
	"news-system/internal/router"
	"news-system/internal/service"
)

func main() {
	godotenv.Load()

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("DB error:", err)
	}
	defer pool.Close()

	q := db.New(pool)
	svc := service.NewNewsService(q)

	h := handler.NewHandler(svc)

	srv := router.Setup(h)
	addr := ":8080"
	log.Println("Server started on", addr)
	log.Fatal(http.ListenAndServe(addr, srv))
}
