import http from 'k6/http';
import { check } from 'k6';
export const options = { vus: 10, duration: '20s' };
export default function () {
  const nid = `1:${Math.floor(Math.random() * 1e6)}:push`;
  const res = http.post('http://localhost:8085/v1/events',
    JSON.stringify({ nid, type: 'opened' }),
    { headers: { 'Content-Type': 'application/json' } });
  check(res, { 'event 204': r => r.status === 204 });
}
