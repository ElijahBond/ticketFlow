CREATE TABLE IF NOT EXISTS bookings (
    id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    seat_id INT NOT NULL,
    buyer_id INT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'paid', 'expired')),
    expires_at TIMESTAMPTZ NOT NULL,
    FOREIGN KEY (seat_id) REFERENCES seats(id),
    FOREIGN KEY (buyer_id) REFERENCES users(id)
);

CREATE UNIQUE INDEX bookings_one_live_per_seat
ON bookings (seat_id)
WHERE status IN ('active', 'paid');