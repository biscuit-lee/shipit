# Shipit

Shipit is a Go web app that helps you decide whether to send packages separately or together. Enter the package weights and the weight limit per parcel. Shipit shows you how to pack them, which carrier costs the least and how much you could save.

![Shipit demo showing two packages combined into one parcel for a simulated saving of 65 SEK](docs/media/shipit-demo.gif)

[Download the 20-second demo with sound (MP4, 2.4 MB)](https://raw.githubusercontent.com/biscuit-lee/shipit/master/docs/media/shipit-demo.mp4)

## Example

You have two packages weighing 6 kg and 4 kg. With a 10 kg limit, you can send them in one parcel.

| Shipping option | Cheapest carrier | Total cost |
| --- | --- | ---: |
| Send two parcels | PostNord | 180 SEK |
| Send one parcel | UPS | 115 SEK |

**Sending them together saves 65 SEK (36.11%)** in this example. The cheapest carrier also changes, which is why Shipit compares prices for both options.

The demo uses fictional rates for DHL, PostNord and UPS. It doesn’t book shipments. Shipit checks weight only, so you still need to check that the items fit and can travel together safely.

## How it works

Shipit uses Go for the web app and HTTP API. Docker Compose runs the app and three simulated carrier services.

- **Packing.** For up to 10 packages, Shipit [finds the fewest parcels possible](shipment.go#L105). For larger shipments, it packs heavier items first. This is faster but can use more parcels.
- **Comparing prices.** Shipit asks all three carriers for prices at the same time. If one fails, Shipit [shows which carrier was unavailable](optimize.go) and uses the remaining carriers that returned both prices.
- **Handling busy periods.** By default, Shipit handles up to 200 price requests at once. It turns away extra requests while keeping health checks available. See the [k6 load tests](loadtests/admission.md).

[GitHub Actions](.github/workflows/ci.yml) runs tests on each push and pull request. You can also use [Prometheus](docs/observability.md) to track request times and errors.

## Run the demo

With Docker running and Compose v2 or newer installed, run this from the project folder.

```sh
docker compose up --build --wait --wait-timeout 90
```

Open [Shipit](http://127.0.0.1:8080) and select **Try sample shipment**. You should see the 65 SEK saving from the example above.

To stop the demo, run

```sh
docker compose --profile monitoring down
```

## Learn more

- [Developer guide](docs/development.md) — Run without Docker, check the demo and run the tests.
- [API reference](docs/mvp/openapi.yaml) — See what you can send to the API and what it returns.
- [Pricing rules](docs/mvp/README.md) — See how the demo calculates shipping costs.
