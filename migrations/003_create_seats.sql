CREATE TABLE IF NOT EXISTS seats (
    id INT PRIMARY KEY GENERATED ALWAYS AS IDENTITY,
    event_id INT NOT NULL,
    number INT NOT NULL CHECK (number > 0),
    FOREIGN KEY (event_id) REFERENCES events(id),
    UNIQUE (event_id, number)
);