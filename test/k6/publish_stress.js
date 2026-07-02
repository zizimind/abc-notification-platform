import http from 'k6/http';
import { check } from 'k6';
export const options = {
  stages: [{ duration: '30s', target: 20 }, { duration: '1m', target: 100 }, { duration: '20s', target: 0 }],
  thresholds: { http_req_duration: ['p(95)<800'] },
};
export default function () {
  const id = `${__VU}-${__ITER}-${Date.now()}`;
  const body = JSON.stringify({
    product: 'iview', title: `stress ${id}`, channels: ['push', 'live'], priority: 'normal',
    segment: { and: [{ field: 'product', op: 'has', value: 'iview' }, { field: 'country', op: 'in', value: ['AU'] }] },
  });
  const res = http.post('http://localhost:8081/v1/campaigns', body,
    { headers: { 'Content-Type': 'application/json', 'Idempotency-Key': id } });
  check(res, { 'created or limited': r => r.status === 201 || r.status === 429 });
}
