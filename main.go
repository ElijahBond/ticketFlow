package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	DATABASE_URL := os.Getenv("DATABASE_URL")
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, DATABASE_URL)
	if err != nil {
		log.Fatal("DB connection error:", err)
	}

	ctx, cancel := context.WithTimeout(ctx, time.Second*3)

	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		log.Fatal("DB ping error:", err)
	}

	// Handler
	router := newRouter(pool)
	log.Println("Server started on localhost:", port)
	err = http.ListenAndServe(":"+port, router)

	if err != nil {
		log.Fatal("Starting error:", err)
	}

}
