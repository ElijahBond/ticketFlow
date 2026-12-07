package booking

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConcurrencyBooking(t *testing.T) {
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

	// Case 1: конкурентное бронирование
	booingsRepo := NewRepository(pool)
	startCh := make(chan struct{})
	resConcurrency := make(chan error, 50)
	ctxConc, cancelCtxConc := context.WithTimeout(ctx, 5*time.Second)
	defer cancelCtxConc()

	var wg sync.WaitGroup
	wg.Add(50)
	for i := 0; i < 50; i++ {
		go func(i int) {
			defer wg.Done()
			<-startCh
			_, err := booingsRepo.CreateBooking(ctxConc, seatID, buyerID)
			resConcurrency <- err
		}(i)
	}

	close(startCh)
	wg.Wait()
	close(resConcurrency)

	var countNil int
	for err := range resConcurrency {
		if err != nil && !errors.Is(err, ErrSeatIsNotFree) {
			t.Fatal("DB error:", err)
		} else if errors.Is(err, ErrSeatIsNotFree) {
			continue
		}

		countNil++
	}

	if countNil != 1 {
		t.Fatal("НЕудачно, много броней при 50 запросах")
	}

	if countNil == 1 {
		t.Log("удачно, одна бронь при 50 запросах")
	}
}

func TestStatusBooking(t *testing.T) {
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

	// тестовые кейсы
	cases := []struct {
		name         string
		status       string
		expired      bool
		wantSeatBusy bool // от новой попытки бронирования ждём ErrSeatIsNotFree
	}{
		{name: "активная бронь", status: "active", expired: false, wantSeatBusy: true},
		{name: "оплаченное место", status: "paid", expired: false, wantSeatBusy: true},
		{name: "истекшая бронь", status: "active", expired: true, wantSeatBusy: false},
	}

	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctxRun, cancelCtxRun := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancelCtxRun()

			sqlAddSeats := `INSERT INTO seats (event_id, number)
			VALUES ($1, $2)
			RETURNING id;`

			var seatID int
			err = pool.QueryRow(ctxRun, sqlAddSeats, eventID, i+1).Scan(&seatID)
			if err != nil {
				t.Fatal("add first seat error:", err)
			}

			sqlAddBooking := `INSERT INTO bookings (seat_id, buyer_id, status, expires_at)
			VALUES ($1, $2, $3, $4)
			RETURNING id;`

			var bookingID int
			expiresAt := time.Now().Add(10 * time.Minute)
			if tc.expired {
				expiresAt = time.Now().Add(-1 * time.Minute)
			}

			err = pool.QueryRow(ctxRun, sqlAddBooking, seatID, buyerID, tc.status, expiresAt).Scan(&bookingID)
			if err != nil {
				t.Fatal("add booking error:", err)
			}

			booking, err := NewRepository(pool).CreateBooking(ctxRun, seatID, buyerID)
			if tc.wantSeatBusy {
				if !errors.Is(err, ErrSeatIsNotFree) {
					t.Fatal("create booking error", err)
				}
			} else {
				if err != nil || bookingID == booking.ID {
					t.Fatal("create booking error", err)
				}

				t.Logf("создали новую бронь. Был номер брони %v, стал %v", bookingID, booking.ID)
			}

			t.Logf("name= %v", tc.name)
		})
	}
}
