CREATE TABLE IF NOT EXISTS events (
    id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    creator_id INT NOT NULL,
    name TEXT NOT NULL,
    starts_at TIMESTAMPTZ NOT NULL,
    seat_price_cop INT NOT NULL CHECK (seat_price_cop > 0),
    FOREIGN KEY (creator_id) REFERENCES users(id)
);