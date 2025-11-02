import http from 'k6/http';
import { check } from 'k6';
import { Rate } from 'k6/metrics';

export let errorRate = new Rate('errors');

export let options = {
  scenarios: {
    constant_rate: {
      executor: 'constant-arrival-rate',
      rate: 1000, // iterations per second
      timeUnit: '1s',
      duration: '30s',
      preAllocatedVUs: 200,
      maxVUs: 1000,
    },
  },
  thresholds: {
    'errors': ['rate<0.01'],
    'http_req_duration': ['p(95)<500'] // p95 < 500ms
  }
};

export default function () {
  const url = 'http://127.0.0.1:8002/orders';
  const payload = JSON.stringify({ productId: '5' });
  const params = { headers: { 'Content-Type': 'application/json' } };
  const res = http.post(url, payload, params);
  const ok = check(res, {
    'status 201 or 400': (r) => r.status === 201 || r.status === 400,
  });
  if (!ok) errorRate.add(1);
}
