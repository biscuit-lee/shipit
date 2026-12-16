# Quote concurrency

This experiment sends requests to the legacy `POST /quote` endpoint.

Shipit reads positive integer limits at startup. Invalid values stop startup.

| Environment variable | Default concurrent requests |
|---|---:|
| `DHL_MAX_IN_FLIGHT` | 50 |
| `POSTNORD_MAX_IN_FLIGHT` | 200 |
| `UPS_MAX_IN_FLIGHT` | 200 |

Each carrier has its own pool of slots shared by all requests to one Shipit
process. DHL matches the mock's 50 slots. The other defaults are starting
points for these local mocks. Multiple Shipit processes each get their own
limits.

Waiting for a slot counts toward the **5-second aggregation deadline only**.
The **2-second HTTP timeout** starts when the client calls Do after admission.
The earlier deadline wins during the HTTP call. Disconnecting cancels queued
and active calls. The limits bound active calls, while the number of waiting
goroutines depends on incoming traffic.

## Repeating the comparison

Use the same mocks, machine and k6 version for both builds. From the repository
root, start `go run ./mocks/dhl`, `go run ./mocks/postnord`, `go run ./mocks/ups`
and `go run .` in separate terminals. Wait for all four servers to start.
Run each load separately, restarting the four servers between runs to match
the local experiment. Set VUs to 10, 50, 100, 200 and 500 in turn.

```sh
k6 run --quiet --no-usage-report --vus 500 --duration 10s loadtests/quotes.js
```

Compare the **all 3 quotes returned** check separately from **status is 200**.
A partial result can pass the status check. Multiply the request rate by
the fraction of complete responses to estimate complete responses per second.
Current carrier failure logs omit upstream HTTP status codes. With fixed VUs,
each user waits for a response before sending another request, so higher
latency can reduce the request rate.
