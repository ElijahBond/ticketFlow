package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"ticketFlow/internal/booking"
	"ticketFlow/internal/events"
	"ticketFlow/internal/middleware"
	"ticketFlow/internal/payments"
	"ticketFlow/internal/users"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

func main() {
	// ENV
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// DB connect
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

	// redis connect
	REDIS_ADDR := os.Getenv("REDIS_ADDR")

	rdb := redis.NewClient(&redis.Options{
		Addr:     REDIS_ADDR,
		Password: "", // no password
		DB:       0,  // use default DB
		Protocol: 2,
	})

	defer rdb.Close()

	ctxRedis, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	status := rdb.Ping(ctxRedis)
	cancel()
	log.Println("redis connected:", status)

	// repo, service, handler
	usersRepo := users.NewRepository(pool)
	sessionStorage := users.NewSessionStorage(rdb)
	userService := users.NewService(usersRepo, sessionStorage)
	usersHandler := users.NewHandler(userService)

	eventsRepo := events.NewRepository(pool)
	eventsService := events.NewService(eventsRepo)
	eventsHandler := events.NewHandler(eventsService)

	authMiddleware := middleware.NewAuthMiddleware(userService)

	bookingRepo := booking.NewRepository(pool)
	bookingService := booking.NewService(bookingRepo)
	bookingHandler := booking.NewHandler(bookingService)

	paymentsRepo := payments.NewRepository(pool)
	paymentsService := payments.NewService(paymentsRepo, bookingRepo)
	paymentsHandler := payments.NewHandler(paymentsService)

	router := newRouter(usersHandler,
		eventsHandler,
		bookingHandler,
		paymentsHandler,
		authMiddleware)

	log.Println("Server started on localhost:", port)
	err = http.ListenAndServe(":"+port, router)

	if err != nil {
		log.Fatal("Starting error:", err)
	}

}
