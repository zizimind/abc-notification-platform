import http from 'k6/http';
import { check } from 'k6';
export const options = { vus: 1, iterations: 1 };
export default function () {
  check(http.get('http://localhost:8080/healthz'), { 'healthz 200': r => r.status === 200 });
  const res = http.post('http://localhost:8080/v1/signup',
    JSON.stringify({ email: `smoke${Date.now()}@abc.net.au`, password: 'pw', country: 'AU', products: ['iview'] }),
    { headers: { 'Content-Type': 'application/json', 'Idempotency-Key': `smoke${Date.now()}` } });
  check(res, { 'signup 201': r => r.status === 201 });
}
