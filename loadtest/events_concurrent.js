import http from 'k6/http';
import { check } from 'k6';
import { Counter } from 'k6/metrics';
import  exec from 'k6/execution';

export const options = {
    scenarios: {
        booking:{
            executor: 'per-vu-iterations', 
            vus: 100,
            iterations: 1,
            maxDuration: '30s',
        }
    }
};

const counter201 = new Counter('booking_201')
const counter409 = new Counter('booking_409')

export function setup() {
    const runId = Date.now()
    const sessions = [];

    for (let i = 0; i < 100; i++) {
        const email = `load-${i}-${runId}@example.test`;
        const body = JSON.stringify({ display_name: "1", email: email, password: "1", role: "buyer"});
        const params = {
            headers: {
                'Content-Type': 'application/json',
            },
            responseCallback: http.expectedStatuses(201)
        };

        const res = http.post('http://127.0.0.1:8080/register', body, params);
        if (res.status !== 201) {
            throw new Error(`unexpected register status ${res.status}`)
        }

        const body2 = JSON.stringify({ email: email, password: "1"});
        const params2 = {
            headers: {
                'Content-Type': 'application/json',
            },
            responseCallback: http.expectedStatuses(204)
        };

        const login = http.post('http://127.0.0.1:8080/login',body2, params2)
        if (login.status !== 204) {
            throw new Error(`unexpected login status ${login.status}`)
        }

        const c = login.cookies.ticketflow_session_id?.[0]?.value;
        if (!c) {
            throw new Error(`login did not return a session cookie`)
        }

        sessions.push(c)
    }
    return sessions;
}

export default function (sessions) {
    const sessionID = sessions[exec.vu.idInTest-1];
    if (!sessionID) {
        throw new Error(`no session for VU ${exec.vu.idInTest}`);
    }

    const body = JSON.stringify({ seat_id: 4});
    const params = {
        headers: {
            'Content-Type': 'application/json',
            Cookie: `ticketflow_session_id=${sessionID}`,
        },
        responseCallback: http.expectedStatuses(201, 409)
    };

    const res = http.post('http://127.0.0.1:8080/bookings', body, params);

    if (res.status == 201) {
        counter201.add(1)
    }
    if (res.status == 409) {
        counter409.add(1)
    } 

    check(res, { "status is 201 or 409": (res) => res.status === 201 ||res.status === 409 });
}