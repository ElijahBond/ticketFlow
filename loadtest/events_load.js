import http from 'k6/http';
import { check } from 'k6';

export const options = {
  vus: 10,
  duration: '15s',
};

export default function () {
    let res = http.get('http://127.0.0.1:8080/events');

    check(res, { "status is 200": (res) => res.status === 200});
}  