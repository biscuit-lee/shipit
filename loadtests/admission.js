import http from 'k6/http';
import { Counter, Trend } from 'k6/metrics';

export const options = {
    scenarios: {
        quotes: {
            executor: 'constant-arrival-rate',
            rate: 200,
            timeUnit: '1s',
            duration: '15s',
            preAllocatedVUs: 800,
            gracefulStop: '10s',
        },
    },
    summaryTrendStats: ['med', 'p(95)', 'p(99)'],
};

const complete = new Counter('complete_quotes');
const rejected = new Counter('rejected_quotes');
const completeLatency = new Trend('complete_latency', true);
const payload = JSON.stringify({ packages: [{ weightKg: 6 }, { weightKg: 4 }] });

export default function () {
    const res = http.post('http://localhost:8080/quote', payload, {
        headers: { 'Content-Type': 'application/json' },
    });
    const ok = res.status === 200 && res.json().length === 3;
    complete.add(ok ? 1 : 0);
    rejected.add(res.status === 503 ? 1 : 0);
    if (ok) completeLatency.add(res.timings.duration);
}
