package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"ticketFlow/gen/paymentv1"
	"ticketFlow/internal/booking"
	"ticketFlow/internal/events"
	"ticketFlow/internal/middleware"
	"ticketFlow/internal/payments"
	"ticketFlow/internal/users"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	err := run()
	if err != nil {
		log.Fatal("Error run server:", err)
	}
}

func run() error {
	// ENV
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// DB connect
	DATABASE_URL := os.Getenv("DATABASE_URL")
	if DATABASE_URL == "" {
		return fmt.Errorf("empty db address")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, DATABASE_URL)
	if err != nil {
		return fmt.Errorf("DB connection error: %w", err)
	}
	defer pool.Close()

	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)

	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		return fmt.Errorf("DB ping error: %w", err)
	}
	log.Println("Postgre connected")

	// redis connect
	REDIS_ADDR := os.Getenv("REDIS_ADDR")

	rdb := redis.NewClient(&redis.Options{
		Addr:                  REDIS_ADDR,
		Password:              "", // no password
		DB:                    0,  // use default DB
		Protocol:              2,
		ContextTimeoutEnabled: true,
	})

	defer rdb.Close()

	ctxRedis, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	status := rdb.Ping(ctxRedis)
	cancel()
	if status.Err() != nil {
		log.Printf("redis connection error: %v", status.Err())
	} else {
		log.Println("redis connected:", status)
	}

	//
	enableCache := true
	flag := os.Getenv("EVENTS_CACHE_ENABLED")
	if flag == "false" {
		enableCache = false
	}

	// repo, service, handler
	usersRepo := users.NewRepository(pool)
	sessionStorage := users.NewSessionStorage(rdb)
	userService := users.NewService(usersRepo, sessionStorage)
	usersHandler := users.NewHandler(userService)

	demoAccounts := []users.DemoAccount{}
	if os.Getenv("DEMO_ACCOUNTS_ENABLED") == "true" {
		demoCtx, cancelDemo := context.WithTimeout(context.Background(), 5*time.Second)
		demoAccounts, err = userService.PrepareDemoAccounts(demoCtx)
		cancelDemo()
		if err != nil {
			return fmt.Errorf("prepare demo accounts: %w", err)
		}
	}

	eventsRepo := events.NewRepository(pool)
	redisCache := events.NewCache(rdb)
	eventsService := events.NewService(eventsRepo, redisCache, enableCache)
	eventsHandler := events.NewHandler(eventsService)

	authMiddleware := middleware.NewAuthMiddleware(userService)

	bookingRepo := booking.NewRepository(pool)
	bookingService := booking.NewService(bookingRepo)
	bookingHandler := booking.NewHandler(bookingService)

	paymentsRepo := payments.NewRepository(pool)
	paymentReady := make(chan struct{}, 1)
	paymentsService := payments.NewService(paymentsRepo, bookingRepo, paymentReady)
	paymentsHandler := payments.NewHandler(paymentsService)

	// grpc client
	simulatorAddr := os.Getenv("PAYMENT_SIMULATOR_ADDR")
	if simulatorAddr == "" {
		return fmt.Errorf("empty simulator address")
	}
	conn, err := grpc.NewClient(simulatorAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("simulator client: %w", err)
	}
	defer conn.Close()

	client := paymentv1.NewPaymentServiceClient(conn)
	paymentWorker := payments.NewPaymentWorker(paymentsRepo, paymentsService, client, paymentReady)

	// router and starting server
	router := newRouter(usersHandler,
		eventsHandler,
		bookingHandler,
		paymentsHandler,
		authMiddleware,
		demoAccounts)

	log.Println("Server started on localhost:", port)
	r := http.Server{
		Addr:              ":" + port,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
	}

	// Graceful shutdown
	chStop := make(chan error, 1)
	go func() {
		chStop <- r.ListenAndServe()
	}()

	appCtx, cancelApp := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelApp()

	workerDone := make(chan struct{})
	go func() {
		paymentWorker.Start(appCtx)
		close(workerDone)
	}()

	select {
	case err = <-chStop:
	case <-appCtx.Done():
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer shutdownCancel()

		if shutdownErr := r.Shutdown(shutdownCtx); shutdownErr != nil {
			if errors.Is(shutdownErr, context.DeadlineExceeded) {
				log.Printf("HTTP shutdown exceed timeout: %v", shutdownErr)
			} else {
				log.Printf("HTTP shutdown: %v", shutdownErr)
			}

			if err := r.Close(); err != nil {
				log.Printf("HTTP force close: %v", err)
			}
		}

		err = <-chStop
	}

	cancelApp()
	<-workerDone

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("Starting error: %w", err)
	}

	return nil
}
