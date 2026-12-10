package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"ticketFlow/gen/paymentv1"
	"ticketFlow/payment-simulator/internal/simulator"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

func main() {
	err := run()
	if err != nil {
		log.Fatalf("Error run gRPC server: %v", err)
	}
}

func run() error {
	// подключение к БД
	db_addr := os.Getenv("PAYMENT_DATABASE_URL")
	if db_addr == "" {
		return fmt.Errorf("empty db address")
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, db_addr)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	defer pool.Close()

	ctxPing, cancelCtxPing := context.WithTimeout(ctx, 3*time.Second)
	err = pool.Ping(ctxPing)
	cancelCtxPing()

	if err != nil {
		return fmt.Errorf("db ping error: %w", err)
	}
	log.Println("подключение в БД установлено")

	// сборка
	simulatorRepo := simulator.NewRepository(pool)
	simulatorService := simulator.NewService(simulatorRepo)
	simulatorGrpcHandler := simulator.NewGrpcHandler(simulatorService)

	// открытие порта
	addr := os.Getenv("PAYMENT_GRPC_ADDR")
	if addr == "" {
		addr = ":50051"
	}

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		return fmt.Errorf("ошибка при открытии порта: %w", err)
	}

	defer listener.Close()
	fmt.Println("TCP-сервер запущен и слушает порт", addr)

	// создание grpc сервера
	grpcServer := grpc.NewServer()
	paymentv1.RegisterPaymentServiceServer(grpcServer, simulatorGrpcHandler)

	chErr := make(chan error, 1)
	go func() {
		chErr <- grpcServer.Serve(listener)
	}()

	serverCtx, cancelServerCtx := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancelServerCtx()

	select {
	case err = <-chErr:
	case <-serverCtx.Done():
		ch1 := make(chan struct{})

		go func() {
			grpcServer.GracefulStop()
			close(ch1)
		}()

		select {
		case <-ch1:
		case <-time.After(5 * time.Second):
			grpcServer.Stop()
		}

		err = <-chErr
	}

	if err != nil {
		return fmt.Errorf("gRPC server: %w", err)
	}

	return nil
}
