package payments

import (
	"context"
	"errors"
	"fmt"
	"ticketFlow/internal/booking"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct {
	pool *pgxpool.Pool
}

func NewRepository(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r Repository) GetBookingPaymentStatus(ctx context.Context, bookingID, buyerID int) (BookingPaymentStatus, error) {
	const query = `
		SELECT b.id, b.status, b.expires_at, e.id, e.name, e.starts_at, s.number, e.seat_price_cop,
			p.id, COALESCE(p.status, ''), COALESCE(p.status = 'pending' AND p.failure_count > 0, false), t.id
		FROM bookings b
		JOIN seats s ON s.id = b.seat_id
		JOIN events e ON e.id = s.event_id
		LEFT JOIN LATERAL (
			SELECT id, status, failure_count
			FROM payment_attempts
			WHERE booking_id = b.id
			ORDER BY id DESC
			LIMIT 1
		) p ON true
		LEFT JOIN tickets t ON t.booking_id = b.id
		WHERE b.id = $1 AND b.buyer_id = $2`

	var result BookingPaymentStatus
	var latest PaymentStatusAttempt
	var attemptID *int
	err := r.pool.QueryRow(ctx, query, bookingID, buyerID).Scan(
		&result.BookingID, &result.BookingState, &result.ExpiresAt,
		&result.EventID, &result.EventName, &result.StartsAt, &result.SeatNumber, &result.SeatPriceCop,
		&attemptID, &latest.Status, &latest.Retrying, &result.TicketID,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return BookingPaymentStatus{}, ErrBookingNotFound
	}
	if err != nil {
		return BookingPaymentStatus{}, fmt.Errorf("read booking payment status: %w", err)
	}

	if attemptID != nil {
		latest.ID = *attemptID
		result.Attempt = &latest
	}
	return result, nil
}

func (r Repository) CreatePayment(
	ctx context.Context,
	bookingId, userID int,
	idempotencyKey string) (PaymentAttempt, error) {
	sqlSearchBooking := `SELECT buyer_id, status, expires_at
    FROM bookings WHERE id = $1
    FOR UPDATE;`

	sqlIdempotency := `SELECT id, status,created_at
	FROM payment_attempts
	WHERE  booking_id = $1 AND idempotency_key = $2;`

	sqlInsertPayment := `INSERT INTO payment_attempts (created_at, booking_id, status, idempotency_key)
	VALUES ($1, $2, 'pending', $3)
	RETURNING id, status, created_at;`

	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("payment transaction error: %w", err)
	}
	defer tx.Rollback(ctx)

	// ищем бронь
	var b booking.Booking
	err = tx.QueryRow(ctx, sqlSearchBooking, bookingId).Scan(&b.BuyerID, &b.Status, &b.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PaymentAttempt{}, ErrBookingNotFound
		}
		return PaymentAttempt{}, fmt.Errorf("search booking: %w", err)
	}

	if userID != b.BuyerID {
		return PaymentAttempt{}, ErrAnotherUser
	}

	// ищем попытку оплаты
	var p PaymentAttempt
	p.BookingID = bookingId
	p.IdempotencyKey = idempotencyKey

	err = tx.QueryRow(ctx, sqlIdempotency, bookingId, idempotencyKey).Scan(&p.ID, &p.Status, &p.CreatedAt)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return PaymentAttempt{}, fmt.Errorf("find payment attempt error: %w", err)
	}

	if err == nil {
		return p, nil
	}

	// проверяем истекла бронь или нет
	var timeNow time.Time
	err = tx.QueryRow(ctx, "SELECT clock_timestamp();").Scan(&timeNow)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("DB error: %w", err)
	}

	if b.Status == "paid" {
		return PaymentAttempt{}, ErrPayedAttempt
	}

	if !b.ExpiresAt.After(timeNow) || b.Status == "expired" {
		return PaymentAttempt{}, ErrExpiredAttempt
	}

	// создаем новый платеж
	var pgErr *pgconn.PgError
	err = tx.QueryRow(ctx, sqlInsertPayment, timeNow, bookingId, idempotencyKey).Scan(&p.ID, &p.Status, &p.CreatedAt)
	if err != nil {
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "payment_attempts_pending_attempts" {
			return PaymentAttempt{}, ErrAlreadyCheckingPayment
		}
		return PaymentAttempt{}, fmt.Errorf("inserting payment attempt error: %w", err)
	}

	err = tx.Commit(ctx)
	if err != nil {
		return PaymentAttempt{}, fmt.Errorf("commit transaction error: %w", err)

	}

	return p, nil
}

func (r Repository) UpdatePaymentStatus(
	ctx context.Context,
	tx pgx.Tx,
	attemptID int,
	newStatus string) (changed bool, err error) {
	if newStatus != "success" && newStatus != "denied" {
		return false, fmt.Errorf("invalid status")
	}

	sql := `SELECT status FROM payment_attempts WHERE id = $1 FOR UPDATE;`
	sqlUpdate := `UPDATE payment_attempts
	SET status = $1
	WHERE id = $2 AND status = 'pending';`

	var currentStatus string
	err = tx.QueryRow(ctx, sql, attemptID).Scan(&currentStatus)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrPaymentNotFound
		}
		return false, fmt.Errorf("search payment: %w", err)
	}

	if (currentStatus == "success" || currentStatus == "denied") && newStatus == currentStatus {
		return false, nil
	}

	if currentStatus == "denied" || currentStatus == "success" {
		return false, fmt.Errorf("invalid state transition")
	}

	tag, err := tx.Exec(ctx, sqlUpdate, newStatus, attemptID)
	if err != nil {
		return false, fmt.Errorf("update payment status: %w", err)
	}
	if tag.RowsAffected() == 0 || tag.RowsAffected() > 1 {
		return false, fmt.Errorf("unexpected number of lines")
	}

	return true, nil
}

func (r Repository) GetBookingID(ctx context.Context, tx pgx.Tx, attemptID int) (bookingID int, err error) {
	sql := `SELECT booking_id FROM payment_attempts WHERE id = $1;`

	err = tx.QueryRow(ctx, sql, attemptID).Scan(&bookingID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, ErrPaymentNotFound
		}
		return 0, fmt.Errorf("get book id error: %w", err)
	}

	return bookingID, nil
}

func (r Repository) GetPendingsPayments(ctx context.Context) (idPayments []int, err error) {
	sql := `SELECT id FROM payment_attempts
	WHERE status = 'pending' AND next_try <= clock_timestamp()
	ORDER BY failure_count ASC, created_at ASC
	LIMIT 20;`

	rows, err := r.pool.Query(ctx, sql)
	if err != nil {
		return []int{}, fmt.Errorf("get pendings payments: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id int
		err := rows.Scan(&id)
		if err != nil {
			return []int{}, err
		}

		idPayments = append(idPayments, id)
	}

	if err = rows.Err(); err != nil {
		return []int{}, err
	}

	return idPayments, nil
}

func (r Repository) IncreaseFailure(ctx context.Context, id int) error {
	sql := `UPDATE payment_attempts
		SET failure_count = failure_count + 1,
		next_try = clock_timestamp()
		+ make_interval(secs => LEAST(60, POWER(2, LEAST(failure_count + 1, 6)))::int)
		+ random() * INTERVAL '1 second'
		WHERE id = $1 AND status = 'pending';`

	_, err := r.pool.Exec(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("increase failure: %w", err)
	}

	return nil
}

func (r Repository) SetAsidePayment(ctx context.Context, id int) error {
	sql := `UPDATE payment_attempts
		SET next_try = NULL
		WHERE id = $1 AND status = 'pending';`

	_, err := r.pool.Exec(ctx, sql, id)
	if err != nil {
		return fmt.Errorf("set aside payment: %w", err)
	}

	return nil
}
