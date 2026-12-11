package payments

import (
	"context"
	"fmt"
	"os"
	"testing"
	"ticketFlow/gen/paymentv1"
	"ticketFlow/internal/booking"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
)

type successfulPaymentClient struct {
	paymentv1.PaymentServiceClient
	called chan int64
}

func (c successfulPaymentClient) ProcessPayment(ctx context.Context, req *paymentv1.ProcessPaymentRequest, _ ...grpc.CallOption) (*paymentv1.ProcessPaymentResponse, error) {
	c.called <- req.GetAttemptId()
	return &paymentv1.ProcessPaymentResponse{Status: paymentv1.PaymentStatus_PAYMENT_STATUS_SUCCESS}, nil
}

// A new committed payment must wake an idle worker without waiting for its
// 15-minute safety poll. The resulting ticket still goes through the normal
// transactional application path.
func TestWorkerWakesOnNewPayment(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	ctx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDB()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	var database string
	if err := pool.QueryRow(ctx, "SELECT current_database()").Scan(&database); err != nil || database != "ticketflow_test" {
		t.Fatalf("test requires ticketflow_test, got %q: %v", database, err)
	}

	var buyerID, eventID, seatID, bookingID int
	email := fmt.Sprintf("worker-%d@example.com", time.Now().UnixNano())
	if err := pool.QueryRow(ctx, `INSERT INTO users (display_name, email, password_hash, role)
		VALUES ('worker test', $1, 'hash', 'buyer') RETURNING id`, email).Scan(&buyerID); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, item := range []struct {
			query string
			id    int
		}{
			{"DELETE FROM tickets WHERE booking_id = $1", bookingID},
			{"DELETE FROM payment_attempts WHERE booking_id = $1", bookingID},
			{"DELETE FROM bookings WHERE id = $1", bookingID},
			{"DELETE FROM seats WHERE id = $1", seatID},
			{"DELETE FROM events WHERE id = $1", eventID},
			{"DELETE FROM users WHERE id = $1", buyerID},
		} {
			if item.id != 0 {
				if _, err := pool.Exec(cleanupCtx, item.query, item.id); err != nil {
					t.Errorf("cleanup: %v", err)
				}
			}
		}
	})
	if err := pool.QueryRow(ctx, `INSERT INTO events (creator_id, name, starts_at, seat_price_cop)
		VALUES ($1, 'worker test event', '2030-01-01T12:00:00Z', 1000) RETURNING id`, buyerID).Scan(&eventID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO seats (event_id, number)
		VALUES ($1, 1) RETURNING id`, eventID).Scan(&seatID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO bookings (seat_id, buyer_id, status, expires_at)
		VALUES ($1, $2, 'active', clock_timestamp() + INTERVAL '10 minutes') RETURNING id`, seatID, buyerID).Scan(&bookingID); err != nil {
		t.Fatal(err)
	}
	// A future retry must provide a wake-up time without being processed now.
	var scheduledID int
	if err := pool.QueryRow(ctx, `INSERT INTO payment_attempts
		(booking_id, status, idempotency_key, next_try)
		VALUES ($1, 'pending', 'scheduled-check', clock_timestamp() + INTERVAL '30 seconds')
		RETURNING id`, bookingID).Scan(&scheduledID); err != nil {
		t.Fatal(err)
	}
	repo := NewRepository(pool)
	due, nextTry, err := repo.GetPendingSchedule(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(due) != 0 || time.Until(nextTry) < 25*time.Second {
		t.Fatalf("future retry was not scheduled correctly: due=%v next=%v", due, nextTry)
	}
	if _, err := pool.Exec(ctx, "DELETE FROM payment_attempts WHERE id = $1", scheduledID); err != nil {
		t.Fatal(err)
	}

	wake := make(chan struct{}, 1)
	service := NewService(repo, booking.NewRepository(pool), wake)
	client := successfulPaymentClient{called: make(chan int64, 1)}
	worker := NewPaymentWorker(repo, service, client, wake)
	workerCtx, stopWorker := context.WithCancel(context.Background())
	workerDone := make(chan struct{})
	go func() {
		worker.Start(workerCtx)
		close(workerDone)
	}()
	t.Cleanup(func() {
		stopWorker()
		<-workerDone
	})

	// Give the startup scan time to finish so this checks the sleeping path.
	time.Sleep(150 * time.Millisecond)
	attempt, err := service.CreatePaymentAttempt(ctx, buyerID, bookingID, "buyer", "worker-wake-test")
	if err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-client.called:
		if got != int64(attempt.ID) {
			t.Fatalf("worker processed attempt %d, want %d", got, attempt.ID)
		}
	case <-time.After(time.Second):
		t.Fatal("new payment did not wake the worker promptly")
	}

	deadline := time.After(time.Second)
	for {
		var status string
		var tickets int
		err := pool.QueryRow(ctx, `SELECT status, (SELECT count(*) FROM tickets WHERE booking_id = $1)
			FROM payment_attempts WHERE id = $2`, bookingID, attempt.ID).Scan(&status, &tickets)
		if err != nil {
			t.Fatal(err)
		}
		if status == "success" && tickets == 1 {
			return
		}
		select {
		case <-deadline:
			t.Fatalf("payment was not applied: status=%q tickets=%d", status, tickets)
		case <-time.After(20 * time.Millisecond):
		}
	}
}
