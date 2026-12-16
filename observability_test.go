package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func scrape(t *testing.T, handler http.Handler, expected ...string) string {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != 200 {
		t.Fatalf("metrics returned %d", w.Code)
	}
	body := w.Body.String()
	for _, line := range expected {
		if !strings.Contains(body, line+"\n") {
			t.Errorf("missing metric %s", line)
		}
	}
	return body
}

func TestMetricsIsolation(t *testing.T) {
	mux := newMux(nil, 1)
	postJSON(t, mux, "/optimize", nil, 400)
	scrape(t, mux, `shipit_http_requests_total{outcome="invalid",route="/optimize",status="400"} 1`)
	if strings.Contains(scrape(t, newMux(nil, 1)), "shipit_http_requests_total{") {
		t.Error("metrics leaked across servers")
	}
}

func TestPartialQuoteTelemetry(t *testing.T) {
	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	ids := make(chan string, 2)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ids <- r.Header.Get("X-Request-ID")
		if strings.HasPrefix(r.URL.Path, "/secret") {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{"carrierName":"DHL","currency":"SEK","simulated":true,"baselineOre":20000,"consolidatedOre":16000}`))
	}))
	defer upstream.Close()
	mux := instrumentedMux([]CarrierEndpoint{{CarrierName: "DHL", URL: upstream.URL + "/quote"}, {CarrierName: "UPS", URL: upstream.URL + "/secret/quote"}}, 1, logger)
	body := bytes.ReplaceAll(example(t, "shipment"), []byte(`"A"`), []byte(`"secret"`))
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("POST", "/optimize?secret", bytes.NewReader(body)))
	id := w.Header().Get("X-Request-ID")
	if w.Code != 200 || id == "" || len(ids) != 2 || <-ids != id || <-ids != id {
		t.Fatal("expected correlated partial comparison")
	}
	metrics := scrape(t, mux,
		`shipit_http_requests_total{outcome="partial",route="/optimize",status="200"} 1`,
		`shipit_carrier_requests_total{carrier="DHL",operation="compare",outcome="success"} 1`,
		`shipit_carrier_requests_total{carrier="UPS",operation="compare",outcome="failed"} 1`,
		`shipit_carrier_wait_duration_seconds_count{carrier="DHL"} 1`,
		`shipit_carrier_request_duration_seconds_count{carrier="DHL",operation="compare"} 1`,
		`shipit_http_request_duration_seconds_count{route="/optimize"} 1`)
	if strings.Contains(metrics, id) || strings.Contains(logs.String()+metrics, "secret") || strings.Contains(logs.String(), upstream.URL) {
		t.Error("telemetry leaked sensitive data or used request IDs as labels")
	}
	lines := strings.Split(strings.TrimSpace(logs.String()), "\n")
	if len(lines) != 2 {
		t.Fatalf("expected one carrier failure and one completion, got %d logs", len(lines))
	}
	for _, line := range lines {
		var fields map[string]any
		if json.Unmarshal([]byte(line), &fields) != nil || fields["request_id"] != id || fields["route"] != "/optimize" || fields["simulated"] != true {
			t.Errorf("unexpected fields %s", line)
		}
		if fields["msg"] == "request completed" && (fields["package_count"] != 2.0 || fields["parcel_count"] != 1.0 || fields["carriers_available"] != 1.0) {
			t.Error("missing shipment counts")
		}
	}
}

func TestTelemetryDuringOverload(t *testing.T) {
	server, started, canceled := newPendingCarrier(t)
	mux := newMux([]CarrierEndpoint{{CarrierName: "DHL", URL: server.URL, slots: make(chan struct{}, 1)}}, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "POST", "/optimize", bytes.NewReader(example(t, "shipment")))
	done := make(chan struct{})
	go func() { defer close(done); mux.ServeHTTP(httptest.NewRecorder(), req) }()
	if !waitForCarrierSignal(t, started, "active carrier") {
		return
	}
	postJSON(t, mux, "/quote", nil, 503)
	scrape(t, mux, `shipit_requests_in_flight{route="/optimize"} 1`, `shipit_carrier_in_flight{carrier="DHL"} 1`, `shipit_http_requests_total{outcome="rejected",route="/quote",status="503"} 1`)
	cancel()
	if !waitForCarrierSignal(t, done, "aggregate exit") || !waitForCarrierSignal(t, canceled, "carrier exit") {
		return
	}
	// The canceled handler can finish before its buffered worker reports.
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(scrape(t, mux), `shipit_carrier_requests_total{carrier="DHL",operation="compare",outcome="canceled"} 1`) {
		if time.Now().After(deadline) {
			t.Fatal("carrier cancellation was not observed")
		}
	}
	scrape(t, mux, `shipit_requests_in_flight{route="/optimize"} 0`, `shipit_carrier_in_flight{carrier="DHL"} 0`, `shipit_http_requests_total{outcome="canceled",route="/optimize",status="none"} 1`)
}

func TestTelemetryTimeout(t *testing.T) {
	server, _, _ := newPendingCarrier(t)
	mux := newMux([]CarrierEndpoint{{CarrierName: "UPS", URL: server.URL, slots: make(chan struct{}, 1)}}, 1)
	postJSON(t, mux, "/optimize", example(t, "shipment"), 502)
	scrape(t, mux,
		`shipit_http_requests_total{outcome="failed",route="/optimize",status="502"} 1`,
		`shipit_carrier_requests_total{carrier="UPS",operation="compare",outcome="timeout"} 1`,
		`shipit_carrier_in_flight{carrier="UPS"} 0`)
}
