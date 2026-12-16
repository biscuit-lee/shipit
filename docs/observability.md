# Observing Shipit

Shipit exposes Prometheus text at `GET /metrics` on port 8080. Scrapes and
health checks bypass admission control. Only the three application POST
routes generate application request metrics and completion logs. Prices
from every carrier are **simulated**. No shipment is booked.

With Shipit and its three carrier mocks running, submit the sample and
inspect the resulting series.

```sh
curl -i -H 'Content-Type: application/json' --data-binary @docs/mvp/examples/shipment.json http://localhost:8080/optimize
curl -fsS http://localhost:8080/metrics | grep '^shipit_'
```

Metrics are local to the running process and reset on restart. The registry
also includes Go runtime and process collectors. Keep the metrics route
on a trusted network.

| Metric | Interpretation |
| --- | --- |
| `shipit_http_requests_total` | Counts by route, status and outcome. Both complete and partial quotes can return 200. Admission rejections return 503. |
| `shipit_http_request_duration_seconds` | Histogram by route, including fast rejections and failures. |
| `shipit_requests_in_flight` | Active handlers by route after admission. Packing has no admission gate. |
| `shipit_carrier_requests_total` | Counts by carrier, operation (quote or compare) and outcome. Includes attempts canceled before HTTP dispatch. |
| `shipit_carrier_request_duration_seconds` | Histogram by carrier and operation, including queueing, HTTP and validation. |
| `shipit_carrier_wait_duration_seconds` | Histogram of time waiting for a carrier slot, including interrupted waits. |
| `shipit_carrier_in_flight` | Active outbound calls by carrier. Waiting goroutines are excluded. |

For complete optimizations per second and p95 queue time by carrier,
use these PromQL queries over a window with multiple scrapes.

```promql
sum(rate(shipit_http_requests_total{route="/optimize",outcome="complete"}[5m]))
```

```promql
histogram_quantile(0.95, sum by (le, carrier) (rate(shipit_carrier_wait_duration_seconds_bucket[5m])))
```

The service writes JSON to stdout. Match the response's `X-Request-ID`
to `request_id` on completion and failed carrier events. The same generated
ID travels to each mock. Successful optimization logs include package,
parcel and available-carrier counts. Request bodies, package IDs, query
strings and carrier URLs are omitted. Request IDs never become metric labels.

Carrier outcome `timeout` indicates the two-second HTTP timeout. The
five-second shared deadline includes waiting and produces `deadline`.
A disconnected client produces `canceled`, with status `none` if no
response was written. Worker measurements can finish just after the
canceled handler returns.
