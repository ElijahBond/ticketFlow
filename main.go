package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"ticketFlow/internal/events"
	"ticketFlow/internal/users"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// ENV
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	DATABASE_URL := os.Getenv("DATABASE_URL")

	// DB connect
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

	// repo, service, handler
	usersRepo := users.NewRepository(pool)
	userService := users.NewService(usersRepo)
	usersHandler := users.NewHandler(userService)

	eventsRepo := events.NewRepository(pool)
	eventsService := events.NewService(eventsRepo)
	eventsHandler := events.NewHandler(eventsService)

	router := newRouter(usersHandler, eventsHandler)

	log.Println("Server started on localhost:", port)
	err = http.ListenAndServe(":"+port, router)

	if err != nil {
		log.Fatal("Starting error:", err)
	}

}
