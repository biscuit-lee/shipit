"""Check the running Shipit demo with Python's standard library."""

import json
import os
from pathlib import Path
from urllib.request import Request, urlopen


BASE = os.getenv("SHIPIT_URL", "http://127.0.0.1:8080").rstrip("/")
EXAMPLES = Path(__file__).resolve().parents[1] / "docs" / "mvp" / "examples"


def get(path):
    with urlopen(BASE + path, timeout=10) as response:
        return response.read()


def main():
    if get("/health").strip() != b"Server is healthy":
        raise SystemExit("Unexpected health response")
    if b"Simulated estimates in SEK" not in get("/"):
        raise SystemExit("Missing simulated pricing notice")
    for path in ("/web/app.js", "/web/preview.js", "/web/style.css", "/web/vendor/gsap.min.js"):
        if not get(path):
            raise SystemExit(f"Empty browser asset {path}")

    sample = get("/sample.json")
    if json.loads(sample) != json.loads((EXAMPLES / "shipment.json").read_bytes()):
        raise SystemExit("The browser sample differs from the shipment fixture")
    request = Request(
        BASE + "/optimize", data=sample, headers={"Content-Type": "application/json"}
    )
    with urlopen(request, timeout=10) as response:
        if not response.headers.get("X-Request-ID"):
            raise SystemExit("Missing request ID on optimization response")
        result = json.load(response)
    expected = json.loads((EXAMPLES / "result.json").read_bytes())
    if result != expected or result.get("simulated") is not True:
        raise SystemExit(f"Unexpected comparison for sample shipment: {result}")
    expected_metric = (
        b'shipit_http_requests_total{outcome="complete",route="/optimize",status="200"} '
    )
    if not any(
        line.startswith(expected_metric) and float(line.split()[-1]) >= 1
        for line in get("/metrics").splitlines()
    ):
        raise SystemExit("Metrics did not record the successful optimization")
    print("Shipit demo passed. Three simulated quotes, one parcel, 65 SEK saved.")


if __name__ == "__main__":
    main()
