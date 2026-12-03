CREATE TABLE IF NOT EXISTS payment_attempts (
    id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    booking_id INT NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('pending', 'success', 'denied')),
    created_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP,
    idempotency_key TEXT NOT NULL,
    FOREIGN KEY (booking_id) REFERENCES bookings(id)
);

CREATE UNIQUE INDEX payment_attempts_same_attempts
ON payment_attempts (booking_id, idempotency_key);

CREATE UNIQUE INDEX payment_attempts_pending_attempts
ON payment_attempts (booking_id)
WHERE status IN ('pending');