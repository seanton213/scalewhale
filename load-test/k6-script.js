/**
 * scalewhale load test
 *
 * Drives POST /work requests to trigger CPU-based HPA scale-up, then tapers
 * off so you can watch scale-down with the stabilization window in effect.
 *
 * Usage:
 *   k6 run load-test/k6-script.js
 *   BASE_URL=http://my-cluster k6 run load-test/k6-script.js
 *   k6 run --vus 20 --duration 3m load-test/k6-script.js   # override stages
 */

import http from 'k6/http';
import { check, sleep } from 'k6';

export const options = {
  stages: [
    { duration: '30s', target: 5  },  // ramp up
    { duration: '2m',  target: 15 },  // hold — HPA should scale up here
    { duration: '30s', target: 5  },  // partial ramp down
    { duration: '1m',  target: 0  },  // drain — watch scale-down stabilization
  ],
  thresholds: {
    http_req_failed:   ['rate<0.01'],       // <1% errors
    http_req_duration: ['p(95)<3000'],      // 95th percentile under 3s
  },
};

const BASE_URL = __ENV.BASE_URL || 'http://localhost:8080';

export default function () {
  // Each VU burns 500ms of CPU on a single pod. With many concurrent VUs
  // this quickly saturates the 100m request → 50% threshold → scale-up.
  const res = http.post(`${BASE_URL}/work?ms=500`, null, {
    tags: { name: 'work' },
  });

  check(res, {
    'status 200': (r) => r.status === 200,
    'has iterations': (r) => JSON.parse(r.body).iterations > 0,
  });

  sleep(0.1);
}
