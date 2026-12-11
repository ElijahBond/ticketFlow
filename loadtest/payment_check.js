import http from 'k6/http';
import { check } from 'k6';
import  exec from 'k6/execution';
import { Trend } from 'k6/metrics';

export const options = {
  scenarios: {
        payment:{
            executor: 'per-vu-iterations', 
            vus: 50,
            iterations: 1,
            maxDuration: '30s',
        }
    }
};

const paymentAttemptHttpMs = new Trend('payment_attempt_http_ms', true);

export function setup () {
    const sessionID = __ENV.SESSION_ID;
    if (!sessionID) {
        throw new Error('SESSION_ID не задан');
    }

    let res = http.get('http://localhost:8080/events/2/seats');
    if (res.status !== 200) {
        throw new Error(`seats request failed: ${res.status}`)
    }

    const seats = res.json()
    const selectedSeats = seats.filter(seat => seat.number >= 2 && seat.number <= 51)    

    if (selectedSeats.length !== 50) {
        throw new Error(`unexpected seats amount: ${selectedSeats.length}`)
    } 

    let bookings = []
    // 
    for (let i = 0; i < 50; i++) {
        const body = JSON.stringify({ seat_id: selectedSeats[i].id});
        const params = {
        headers: {
            'Content-Type': 'application/json',
            Cookie: `ticketflow_session_id=${sessionID}`,
        },
            responseCallback: http.expectedStatuses(201)
        };

        let res1 = http.post('http://localhost:8080/bookings', body, params);
        if (res1.status !== 201) {
            throw new Error(`unexpected post booking status ${res1.status}`)
        }

        let id = res1.json().id
        bookings.push(id)
    }
    
    return bookings;
}

export default function (bookings) {
    const bookingId = bookings[exec.vu.idInTest-1];
    if (!bookingId) {
        throw new Error(`no booking for VU ${exec.vu.idInTest}`);
    }

    const params = {
        headers: {
            'Content-Type': 'application/json',
            Cookie: `ticketflow_session_id=${__ENV.SESSION_ID}`,
            'Idempotency-Key': `load-payment-${bookingId}`
        },
        responseCallback: http.expectedStatuses(200)
    };

    let res = http.post(`http://localhost:8080/bookings/${bookingId}/payment-attempts`, null, params);
    paymentAttemptHttpMs.add(res.timings.duration);
    
    check(res, { "status is 200": (res) => res.status === 200});
}  


// `INSERT INTO seats (event_id, number)
//   SELECT
//   2,
//   i
// FROM generate_series(2, 51) AS i;`