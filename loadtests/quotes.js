import http from 'k6/http';
import { check } from 'k6';

export default function () {
    const payload = JSON.stringify({
        packages: [
            { weightKg: 6 },
            { weightKg: 4 }
        ]
    });

    const params = {
        headers: {
            'Content-Type': 'application/json'
        }
    };

    const res = http.post(
        'http://localhost:8080/quote',
        payload,
        params
    );

    check(res, {
        'status is 200': (r) => r.status === 200,
        'all 3 quotes returned': (r) => {
            try {
                return r.json().length === 3;
            } catch {
                return false;
            }
        }
    });
}