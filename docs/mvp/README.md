# Shipit MVP · simulated shipment comparison

**Contract v1.0.0 · ready for parallel implementation.** [OpenAPI](openapi.yaml) defines the new JSON interfaces. The rules below define cross-field behavior and acceptance criteria. These are product requirements for implementation. Existing routes retain their contracts.

## Visitor experience

A visitor with one compatible batch can answer three questions in one submission. Which packages go together? Which available carrier offers the lowest simulated price? What would I save compared with the cheapest way to send each package separately?

1. Serve a single responsive form and results view at `GET /` from Go. Use plain HTML, CSS and JavaScript. Keep the form and estimates in page memory. No accounts, cookies, database, saved shipments, booking or real carrier calls.
2. Keep **“Simulated estimates in SEK. Fictional rates for demonstration only. No shipment will be booked.”** visible above the form and label every results view “Simulated quotes”. Use “Try sample shipment” to load the [6 kg + 4 kg example](examples/shipment.json) and immediately submit it. The sample is explicitly a compatible demo batch. Use the same fixture in the browser and tests.
3. For manual entry, support adding and removing labelled rows with stable unique IDs, weights in kg, a 10 kg default parcel capacity and an initially unchecked confirmation. “These packages have the same origin, destination and service, and can safely ship together.” Clear confirmation when editing the demo or changing batch contents. Do not silently drop invalid rows.
4. Send one `POST /optimize`. Show pending status and prevent duplicate submissions. Cancel obsolete requests and clear stale results on edits. Keep inputs on errors. Display the API's error message as text, with a manual resubmit option. No automatic retries.
5. Show cheapest separate and consolidated totals and carrier names, savings in SEK and percent, parcel reduction, contents by ID, weight and remaining capacity. Show all returned carriers with separate, consolidated and same-carrier savings columns. Format öre as SEK with two decimals. If partial, name missing carriers and label the recommendation “Cheapest available”. Never display a missing price as zero. For zero savings, say “Shipping separately costs the same for this plan.” Label exact plans “Minimum parcel count” and heuristic plans “Suggested packing”.
6. Support keyboard use, accessible labels, announced status and errors, and mobile layouts without page-level horizontal scrolling. Render API strings as text. Use no tracking or persistent storage. Return `Cache-Control: no-store` on optimization responses.

## Business rules

A **package** is an indivisible input. A **parcel** is one billable unit containing one or more packages. A **shipment** is the single batch. Each scenario uses one carrier for all parcels. One common weight limit applies to every carrier. Assume zero packaging weight and cost. Exclude dimensions, route pricing, taxes, insurance, delivery-speed differences and mixed-carrier routing. Compatibility is user-attested. Shipit cannot verify physical fit or shipping restrictions.

Accept one strict JSON object up to 1 MiB. Reject unknown fields and trailing data. Require 1–1,000 unique, case-sensitive package IDs matching the contract, positive weights no greater than capacity and explicit confirmation. Capacity is 0.001–30 kg. Accept whole grams only. Parse kg exactly as decimals and reject fractional grams before conversion. No rounding of input weights.

Ship each input separately for the baseline. Pack the same inputs once for consolidation. Every package appears exactly once, total grams are conserved and no parcel exceeds capacity. No merging is a valid result. Use exact packing for 1–10 inputs with all four optimizations. Use FFD for 11–1,000 and set `optimal: false`, even if the answer happens to be optimal. Keep the legacy exact endpoint's threshold of 15.

### Fictional rates for the three mock comparison routes

| Carrier | SEK per parcel | SEK per kg | Cheapest for a single parcel of |
|---|---:|---:|---:|
| DHL | 40 | 12 | 2 kg at 64 SEK |
| PostNord | 55 | 7 | 5 kg at 90 SEK |
| UPS | 85 | 3 | 10 kg at 115 SEK |

For each scenario calculate `parcelCount × baseOre + (totalGrams × rateOrePerKg + 500) div 1000` using int64 and integer division. Round the weight component once per scenario, half up. Because weight is conserved, each eliminated parcel saves exactly one base fee. The lowest price depends on average parcel weight. DHL and PostNord cross at 3 kg, PostNord and UPS at 7.5 kg before rounding. All base fees are positive, so minimizing parcel count minimizes each carrier's total under these assumptions. Revisit this objective before adding tiered pricing or carrier-specific capacities.

Use only carriers with valid totals for **both** scenarios. Sort rows by consolidated price then carrier name ascending. Select the minimum independently for each scenario, breaking ties by ascending carrier name. Use case-sensitive lexical order for all carrier lists. Same-carrier savings subtract that carrier's two totals. Headline savings subtract the two winning totals. Report `100 × savingsOre / baselineOre` rounded half up to two decimals. Use integer arithmetic before formatting. Always calculate from the paired set, including when a carrier fails.

For the sample, PostNord wins the baseline at 180 SEK and UPS wins consolidated at 115 SEK. Headline savings are **65 SEK (36.11%)**. UPS alone saves 85 SEK against its own baseline. If UPS fails, PostNord wins both at 180 and 125 SEK with savings of 55 SEK (30.56%).

## Integration decisions

- **HTTP boundary.** Register `POST /optimize` alongside the existing routes. Extract shared strict body decoding and the five-second request context from the existing quote path. Preserve legacy status codes and bodies through route-specific response handling. Use one admission semaphore for both routes, acquired before decoding. Construct it once in the mux, with separate rejection writers for the legacy text and new JSON errors. Two calls that each allocate a channel would double capacity. Keep `QUOTE_MAX_IN_FLIGHT=200` by default, zero disables it. Leave health, static assets and packing outside this pool.
- **Optimization service.** Validate before fan-out. Adapt integer grams to the engine's exact integer-valued float64 inputs for both weights and capacity. Keep a FIFO of IDs per gram value so equal weights survive reordering. Assign P1, P2, … in engine order and preserve placement order within each parcel. Convert results back to kg at the boundary. Reuse OptimalPacking and FirstFitDecreasing directly. Check context before and after bounded synchronous packing. The current solver cannot interrupt a running search. Do not detach it.
- **Carrier client.** Extract the existing fan-out and collection into one shared typed operation used by both paths. Preserve existing Go entry points as wrappers. Share one context-aware acquire/release helper and one HTTP POST path for both operations. Carry the configured carrier identity through each result, including errors. Use the existing endpoint instances and channels, HTTP client, buffered result delivery and cancellation checks. No independent worker pool, second aggregation loop or self-call to Shipit's HTTP endpoints.
- **Mocks.** On ports 8081–8083 add `POST /compare` alongside legacy quotes. Send both scenarios once per carrier, with grams only. Reject invalid lists, unequal total weights or increased parcel count. Apply the mock's existing delay once per call (300/1000/700 ms respectively). Share DHL's 50-slot mock gate across routes. Keep all legacy tariffs untouched. The mock owns pricing, Shipit owns ranking. No local fallback to CalculatePrice.
- **Reliability.** Keep client limits of 50/200/200 and their environment variables. Queue time uses the five-second overall deadline. The two-second client timeout begins at HTTP Do. Cancel queued and active calls on disconnect. Release acquired slots on every exit. The aggregation context does not impose a socket read deadline. Never log shipment bodies.
- **Failure policy.** Ignore a failed carrier as a pair on non-200, timeout, malformed JSON, wrong identity, missing simulation flag, wrong currency, invalid totals, increased price or changed total with unchanged count. Return 200 with sorted missing names and `partial: true` if any valid pairs remain, otherwise 502. An expired overall deadline takes precedence and yields 504. On client disconnect stop work. Admission failure returns 503 immediately. See OpenAPI for the error envelope and codes.

## Independent work assignments

| Owner | Deliverable | Independent starting point |
|---|---|---|
| Backend | Packing adapter, comparison mocks, shared admission and carrier execution, optimization service and route, serve the browser assets and sample | [Request](examples/shipment.json), [mock payload](examples/comparison.json), [UPS reply](examples/ups.json) |
| Frontend | Static assets in `web/`, relative requests to `/optimize` and `/sample.json` (served from the request fixture). Render returned values without recalculating prices | Stub browser requests with [complete](examples/result.json), [partial](examples/partial.json) and [busy](examples/overloaded.json) fixtures |
| Testing | Black-box contract tests, browser journey, mixed-route overload tests and a separate optimization load script. Backend owns unit tests of internal helpers | OpenAPI and fixtures are the oracle. Use temporary carrier servers and controlled channels. Keep historical artifacts unchanged |

Backend owns Go route registration. Frontend owns `web/index.html` plus its local assets. Serve only those assets and the sample explicitly. Do not expose the repository root. Frontend and testing can use fixture interception until integration. Changes to required fields, rates or example totals must update the contract and fixtures together.

### Acceptance gates

- Validate the OpenAPI document and examples. Check complete and partial sample responses, one carrier, zero carriers, ties at 3 and 7.5 kg, 1 g rounding, and individual winners at 2, 5 and 10 kg. Check that results do not depend on carrier completion order.
- At 10 kg capacity, verify [6,5,3,2,2,2] packs into two parcels, [4,4,6,6] keeps four distinct IDs, [6,6] yields zero savings, and one package remains valid. Check 0.1 + 0.2 at 0.3 kg, 10/11 and 1,000/1,001 inputs, exact capacity and overweight. Reject invalid IDs, duplicate IDs, fractional grams, missing confirmation, unknown fields, extra JSON and oversized streamed bodies before contacting carriers.
- Use bounded waits for cancellation, queueing, invalid replies and timeouts. Saturate one route and verify immediate rejection on the other in both directions. Verify shared carrier peaks, reuse after cancellation and errors, health availability and legacy responses. Use the existing HTTP and race tests plus new tests. Exercise the demo, edits, partial and empty results, manual resubmission, keyboard and mobile in a browser.
- Run `go test ./...`, `go test -race ./...` and the existing packing benchmarks. Keep historical Go and k6 results and scripts intact. Run new k6 measurements separately at 200 arrivals/s for 15 s with 800 preallocated VUs and 10 s drain, with admission disabled and at 100, 200 and 500. Use separate runs for the sample and 100 packages of 1 kg at 10 kg capacity. Record dropped iterations, all and complete throughput, partial and rejection rates, all and complete p95/p99, Shipit peak RSS and sampled goroutines. Keep the existing default pending evidence.
