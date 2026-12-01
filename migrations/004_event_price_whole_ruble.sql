BEGIN;

ALTER TABLE events
DROP CONSTRAINT IF EXISTS events_seat_price_cop_check;

ALTER TABLE events
ADD CONSTRAINT check_seat_price_whole_rub
CHECK (seat_price_cop >= 100 AND seat_price_cop %100 = 0);

COMMIT;