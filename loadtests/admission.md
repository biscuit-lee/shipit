# Quote admission control

`QUOTE_MAX_IN_FLIGHT` defaults to 200 per Shipit process. Set it to 0 to
disable admission control. Negative and malformed values fail startup.
Each admitted `POST /quote` occupies a slot from before body decoding until
the handler returns. A full pool returns HTTP 503 immediately. Health and
packing routes do not need a slot. The pool bounds handler work, but the
HTTP server can still open connections and start goroutines.

A quote request accepts one JSON object up to 1 MiB (413 if oversized)
and up to 10,000 packages (400 if exceeded). The existing carrier limits
and timeouts still apply. The 5-second aggregation context does not set a
socket read deadline for slow uploads.

## Local k6 comparison

Use the existing local mocks and start a fresh Shipit process for each
limit (0, 100, 200, 500). For example, run these in separate terminals.

```sh
QUOTE_MAX_IN_FLIGHT=200 DHL_MAX_IN_FLIGHT=50 POSTNORD_MAX_IN_FLIGHT=200 UPS_MAX_IN_FLIGHT=200 go run .
k6 run --quiet --no-usage-report loadtests/admission.js
```

The script schedules 200 requests/s for 15 seconds with 800 preallocated
VUs and 10 seconds for outstanding requests to finish. Fixed arrivals keep
quick rejections from increasing the offered load. Each request uses the
same two packages as `quotes.js`. For the earlier carrier-only experiment,
set `QUOTE_MAX_IN_FLIGHT=0` when following [the original instructions](README.md).

One run per setting, with no dropped iterations. Rates are k6 summary rates
including drain time. A complete response is HTTP 200 with three quotes.
All other responses in these runs were HTTP 503.

| Limit | Complete / total | 503s | Rejected | Total/s | Complete/s | All p95 / p99 ms | Complete p95 / p99 ms | Peak RSS MiB | Peak goroutines |
|---|---:|---:|---:|---:|---:|---:|---:|---:|---:|
| Disabled | 3001 / 3001 | 0 | 0% | 161.99 | 161.99 | 3250 / 3380 | 3250 / 3380 | 68.7 | 3067 |
| 100 | 1500 / 3001 | 1501 | 50.02% | 202.30 | 101.11 | 1003 / 1010 | 1006 / 1015 | 51.4 | 1656 |
| 200 | 2623 / 3001 | 378 | 12.60% | 186.07 | 162.63 | 1189 / 1203 | 1191 / 1204 | 62.5 | 2304 |
| 500 | 2918 / 3000 | 82 | 2.73% | 175.01 | 170.23 | 2959 / 3002 | 2960 / 3002 | 68.3 | 2929 |

Resource numbers are for Shipit alone. A temporary Go build overlay sampled
`runtime.NumGoroutine()` every 100 ms, including the sampler. Short peaks
can be missed. Peak resident memory is Linux `VmHWM` from
`/proc/<shipit-pid>/status` after the run. The same instrumented executable
and mock binaries were restarted for every setting. No profiling route is
needed.

The default of 200 keeps complete throughput close to the disabled run while
reducing queueing and resource use. It refused 378 requests that the disabled
run completed. Choose 500 if fewer rejections justify roughly three-second
tail latency for this workload. Short runs include startup and drain effects,
so the rates do not establish sustainable capacity.
