# Shipit

Shipit packs a compatible batch into fewer parcels and compares the cost of sending everything separately with the cost of sending the packed parcels.

**All carrier prices are simulated.** DHL, PostNord and UPS are local mocks using fictional SEK rates. No shipments are booked. Shipit checks weight only. Confirm that the items fit physically and can safely travel together.

## Run the demo

Install Docker with Compose v2 or newer and start the engine. From the repository root, run

```sh
docker compose up --build --wait --wait-timeout 90
```

Open [Shipit](http://127.0.0.1:8080) and choose **Try sample shipment**. Two packages weighing 6 kg and 4 kg fit in one 10 kg parcel. The lowest separate estimate is 180 SEK with PostNord. The consolidated estimate is 115 SEK with UPS, saving **65 SEK (36.11%)**.

Compose runs the Go web app and three simulated carriers. Only the app publishes a host port, bound to loopback. The frontend and sample are embedded in the binary. Rebuild after changing them.

With Python 3 installed, check the running demo against the [sample](docs/mvp/examples/shipment.json) and [expected comparison](docs/mvp/examples/result.json).

```sh
python3 scripts/smoke.py
```

If port 8080 is occupied, prefix the startup command with `SHIPIT_PORT=18080` and run `SHIPIT_URL=http://127.0.0.1:18080 python3 scripts/smoke.py`.

To stop the demo, including optional monitoring, run

```sh
docker compose --profile monitoring down
```

## Optional monitoring

```sh
docker compose --profile monitoring up --build --wait --wait-timeout 90
```

Open [Prometheus targets](http://127.0.0.1:9090/targets) and look for the shipit target after the first five-second scrape. Prometheus collects [metrics](http://127.0.0.1:8080/metrics) over the Compose network. See [observability](docs/observability.md) for logging and metrics details.

## Run directly with Go

Use the Go toolchain specified in [go.mod](go.mod). Start each command in its own terminal from the repository root, with the Compose demo stopped.

```sh
go run ./mocks/dhl
go run ./mocks/postnord
go run ./mocks/ups
go run .
```

The same browser and smoke check work for both setups. To call the API directly, run

```sh
curl -fsS -H 'Content-Type: application/json' --data-binary @docs/mvp/examples/shipment.json http://127.0.0.1:8080/optimize
```

The response marks estimates with `"simulated": true`. Prices use integer öre, with 100 öre per SEK. When a carrier fails, Shipit compares the remaining complete price pairs and lists the missing carriers.

## Architecture

The Go service serves the embedded browser UI. The UI posts one batch to `/optimize`, which validates its weights, packs it, and sends the separate and packed parcel weights to each mock's `/compare` endpoint. The mocks calculate prices. Shipit ranks the valid price pairs and returns the packing plan and comparison.

The legacy `/quote` endpoint shares the request admission pool and the per-carrier call limits with `/optimize`. Packing-only requests at `/packing`, health checks, static assets, and metrics bypass the request admission pool.

## Configuration

Shipit reads trusted carrier origins at startup. Supply an HTTP or HTTPS origin without a route, credentials, query or fragment. Shipit adds `/quote` and `/compare`. Compose sets the origins to service names on its private network.

| Origin variable | Native default | Concurrent call limit | Default |
|---|---|---|---:|
| `DHL_BASE_URL` | `http://localhost:8081` | `DHL_MAX_IN_FLIGHT` | 50 |
| `POSTNORD_BASE_URL` | `http://localhost:8082` | `POSTNORD_MAX_IN_FLIGHT` | 200 |
| `UPS_BASE_URL` | `http://localhost:8083` | `UPS_MAX_IN_FLIGHT` | 200 |

Set carrier limits to positive integers. The shared `QUOTE_MAX_IN_FLIGHT` limit defaults to 200 for `POST /quote` and `POST /optimize` together. Excess requests return HTTP 503. Set it to 0 to disable admission control. Health checks remain accessible at `GET /health`.

## Verification

Go tests use temporary HTTP servers. The race detector requires a supported platform with cgo and a C compiler.

```sh
go mod tidy -diff
go vet ./...
go test ./...
go test -race ./...
```

[GitHub Actions](.github/workflows/ci.yml) runs these checks on pushes and pull requests, checks formatting of tracked Go files, validates Compose, builds the demo, and runs the HTTP smoke test. It cleans up the CI stack after each run.

See the [product rules](docs/mvp/README.md), [API contract](docs/mvp/openapi.yaml), [carrier load tests](loadtests/README.md) and [admission benchmark](loadtests/admission.md).
