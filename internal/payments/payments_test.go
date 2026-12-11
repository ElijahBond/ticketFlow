package payments

import (
	"context"
	"os"
	"testing"
	"ticketFlow/internal/booking"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestApplyPaymentResults(t *testing.T) {
	DB_URL := os.Getenv("TEST_DATABASE_URL")
	//DB_URL := os.Getenv("DATABASE_URL")
	if DB_URL == "" {
		t.Skip("адрес тестовой БД не задан")
	}
	t.Log("адрес задан")

	// подключение к БД
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, DB_URL)
	if err != nil {
		t.Fatal("DB connection error:", err)
	}

	defer pool.Close()

	ctx2, cancel := context.WithTimeout(ctx, 3*time.Second)
	err = pool.Ping(ctx2)
	cancel()
	if err != nil {
		t.Fatal("DB ping error:", err)
	}

	// проверка к той ли базе подключились
	sql := `SELECT current_database();`

	ctx3, cancel3 := context.WithTimeout(ctx, 2*time.Second)
	defer cancel3()

	var dbName string
	err = pool.QueryRow(ctx3, sql).Scan(&dbName)
	if err != nil {
		t.Fatal(err)
	}

	if dbName != "ticketflow_test" {
		t.Fatal("db name is not ticketflow_test")
	}

	// подключились успешно
	t.Log("db ticketflow_test connected")

	// очистка таблицы
	ctxTruncate, cancelTr := context.WithTimeout(ctx, 3*time.Second)
	defer cancelTr()

	sqlClearDB := `TRUNCATE TABLE
	users,
	events,
	seats,
	bookings,
	payment_attempts,
	tickets
	RESTART IDENTITY CASCADE;`

	_, err = pool.Exec(ctxTruncate, sqlClearDB)
	if err != nil {
		t.Fatal("error truncate DB:", err)
	}

	// добавил покупателя и артиста
	sqlAddBuyer := `INSERT INTO users (display_name, email, password_hash, role)
	VALUES ('test_name', 't@t.com', 'hash', 'buyer')
	RETURNING id;`

	ctxQuery, cancelCtxUser := context.WithTimeout(ctx, 3*time.Second)
	defer cancelCtxUser()
	var buyerID int

	err = pool.QueryRow(ctxQuery, sqlAddBuyer).Scan(&buyerID)
	if err != nil {
		t.Fatal("add buyer error:", err)
	}

	sqlAddArtist := `INSERT INTO users (display_name, email, password_hash, role)
	VALUES ('test_name_artist', 'a@a.com', 'hash', 'artist')
	RETURNING id;`

	var artistID int
	err = pool.QueryRow(ctxQuery, sqlAddArtist).Scan(&artistID)
	if err != nil {
		t.Fatal("add artist error:", err)
	}

	// добавление мероприятия
	sqlAddEvent := `INSERT INTO events (creator_id, name, starts_at, seat_price_cop)
	VALUES ($1, 'test_name_artist', '2030-01-01T12:00:00Z', 1000)
	RETURNING id;`

	var eventID int
	err = pool.QueryRow(ctxQuery, sqlAddEvent, artistID).Scan(&eventID)
	if err != nil {
		t.Fatal("add event error:", err)
	}

	sqlAddSeats := `INSERT INTO seats (event_id, number)
	VALUES ($1, $2)
	RETURNING id;`

	var seatID int
	err = pool.QueryRow(ctxQuery, sqlAddSeats, eventID, 1).Scan(&seatID)
	if err != nil {
		t.Fatal("add first seat error:", err)
	}

	sqlAddBooking := `INSERT INTO bookings (seat_id, buyer_id, status, expires_at)
	VALUES ($1, $2, 'active', clock_timestamp() + INTERVAL '10 minutes')
	RETURNING id;`

	var bookingID int
	err = pool.QueryRow(ctxQuery, sqlAddBooking, seatID, buyerID).Scan(&bookingID)
	if err != nil {
		t.Fatal("add booking error:", err)
	}

	sqlAddAttempt := `INSERT INTO payment_attempts (booking_id, status, idempotency_key)
	VALUES ($1, 'pending', 'idemp1')
	RETURNING id;`

	var attemptID int
	err = pool.QueryRow(ctxQuery, sqlAddAttempt, bookingID).Scan(&attemptID)
	if err != nil {
		t.Fatal("add payment attempt error:", err)
	}

	// сборка
	service := NewService(NewRepository(pool), booking.NewRepository(pool), nil)
	ctxService, cancelServiceCtx := context.WithTimeout(ctx, 3*time.Second)
	defer cancelServiceCtx()

	// Case 1: успешный исход покупки билета
	// потдверждение платежа
	err = service.ApplyPaymentResult(ctxService, attemptID, "success")
	if err != nil {
		t.Fatal("apply payment result", err)
	}

	// тест повтор запроса оплаты
	attempt, err := service.CreatePaymentAttempt(ctxService, buyerID, bookingID, "buyer", "idemp1")
	if err != nil {
		t.Fatal("second create payment attempt", err)
	}

	if attempt.Status != "success" || attempt.ID != attemptID {
		t.Fatal("mismath status and id payment attempt")
	}

	// тест статуса платежа после оплаты
	sqlStatus := `SELECT status FROM payment_attempts WHERE id = $1;`
	var statusSuccess string

	ctxCheck, cancelCheck := context.WithTimeout(ctx, 3*time.Second)
	defer cancelCheck()
	err = pool.QueryRow(ctxCheck, sqlStatus, attemptID).Scan(&statusSuccess)
	if err != nil {
		t.Fatal("check payment status success", err)
	}

	if statusSuccess != "success" {
		t.Fatal("mismatch payments statuses")
	}

	// тест брони после оплаты
	sqlBookingStaus := `SELECT status FROM bookings WHERE id = $1;`
	var bookingPaid string
	err = pool.QueryRow(ctxCheck, sqlBookingStaus, bookingID).Scan(&bookingPaid)

	if err != nil {
		t.Fatal("check booking paid", err)
	}

	if bookingPaid != "paid" {
		t.Fatal("mismatch bookings statuses")
	}

	// тест билетов после оплаты
	sqlTickets := `SELECT COUNT(*) FROM tickets WHERE booking_id = $1;`
	var amountTickets int

	err = pool.QueryRow(ctxCheck, sqlTickets, bookingID).Scan(&amountTickets)
	if err != nil {
		t.Fatal("check amount tickets", err)
	}

	if amountTickets != 1 {
		t.Fatal("mismath amount tickets")
	}

	// проверка идемпотентности
	err = service.ApplyPaymentResult(ctxService, attemptID, "success")
	if err != nil {
		t.Fatal("apply payment result", err)
	}

	err = pool.QueryRow(ctxCheck, sqlTickets, bookingID).Scan(&amountTickets)
	if err != nil {
		t.Fatal("check amount tickets", err)
	}

	if amountTickets != 1 {
		t.Fatal("mismath amount tickets")
	}

	// Case 2 : отклонённая оплата не должна выдавать билет или досрочно освобождать место
	var seatID2 int
	secondCase, cancelSecondCase := context.WithTimeout(ctx, 3*time.Second)
	defer cancelSecondCase()

	err = pool.QueryRow(secondCase, sqlAddSeats, eventID, 2).Scan(&seatID2)
	if err != nil {
		t.Fatal("add second seat error:", err)
	}

	var bookingID2 int
	err = pool.QueryRow(secondCase, sqlAddBooking, seatID2, buyerID).Scan(&bookingID2)
	if err != nil {
		t.Fatal("add second booking:", err)
	}

	var attemptID2 int
	err = pool.QueryRow(secondCase, sqlAddAttempt, bookingID2).Scan(&attemptID2)
	if err != nil {
		t.Fatal("add payment attempt2 error:", err)
	}

	err = service.ApplyPaymentResult(secondCase, attemptID2, "denied")
	if err != nil {
		t.Fatal("apply payment result", err)
	}

	//  попытка denie, бронь active, билет не выдали
	var statusDenied string
	err = pool.QueryRow(secondCase, sqlStatus, attemptID2).Scan(&statusDenied)
	if err != nil {
		t.Fatal("check payment status denied", err)
	}

	if statusDenied != "denied" {
		t.Fatal("mismatch payments statuses, expected denied")
	}

	var bookingActive string
	err = pool.QueryRow(secondCase, sqlBookingStaus, bookingID2).Scan(&bookingActive)

	if err != nil {
		t.Fatal("check booking denied", err)
	}

	if bookingActive != "active" {
		t.Fatal("mismatch bookings statuses")
	}

	var amountTickets2 int
	err = pool.QueryRow(secondCase, sqlTickets, bookingID2).Scan(&amountTickets2)
	if err != nil {
		t.Fatal("check amount tickets", err)
	}

	if amountTickets2 != 0 {
		t.Fatal("mismath amount tickets")
	}
}
