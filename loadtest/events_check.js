import http from 'k6/http';
import { sleep, check } from 'k6';

export const options = {
  vus: 1,
  iterations: 1
};

export default function () {
    let res = http.get('http://127.0.0.1:8080/events');

    check(res, { "status is 200": (res) => res.status === 200});
    check(res, { "check length = 100": (res) => res.json().length === 100});
}  

// `INSERT INTO events (creator_id, name, starts_at, seat_price_cop)
//   SELECT
//   2,
//   'Event #' || i,
//   NOW()+ INTERVAL '1 year',
//   1000
// FROM generate_series(1, 99) AS i;`