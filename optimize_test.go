package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func example(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile("docs/mvp/examples/" + name + ".json")
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func postJSON(t *testing.T, handler http.Handler, path string, body []byte, want int) []byte {
	t.Helper()
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest("POST", path, bytes.NewReader(body)))
	if w.Code != want {
		t.Fatalf("%s returned %d, want %d: %s", path, w.Code, want, w.Body)
	}
	if path == "/optimize" && w.Header().Get("Cache-Control") != "no-store" {
		t.Error("missing no-store")
	}
	return w.Body.Bytes()
}

func sameJSON(t *testing.T, got, want []byte) {
	t.Helper()
	var a, b any
	if json.Unmarshal(got, &a) != nil || json.Unmarshal(want, &b) != nil || !reflect.DeepEqual(a, b) {
		t.Errorf("got %s, want %s", got, want)
	}
}

func TestOptimizeSample(t *testing.T) {
	expected := example(t, "comparison")
	var endpoints []CarrierEndpoint
	for name, prices := range map[string][2]int{"UPS": {20000, 11500}, "PostNord": {18000, 12500}, "DHL": {20000, 16000}} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "POST" || r.URL.Path != "/compare" {
				t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
				return
			}
			var req json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Error(err)
				return
			}
			sameJSON(t, req, expected)
			json.NewEncoder(w).Encode(map[string]any{"carrierName": name, "simulated": true, "currency": "SEK", "baselineOre": prices[0], "consolidatedOre": prices[1]})
		}))
		defer s.Close()
		endpoints = append(endpoints, CarrierEndpoint{CarrierName: name, URL: s.URL + "/quote"})
	}
	sameJSON(t, postJSON(t, newMux(endpoints, 1), "/optimize", example(t, "shipment"), 200), example(t, "result"))

	for i, c := range endpoints {
		if c.CarrierName == "UPS" {
			failed := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(503) }))
			defer failed.Close()
			endpoints[i].URL = failed.URL + "/quote"
		}
	}
	sameJSON(t, postJSON(t, newMux(endpoints, 1), "/optimize", example(t, "shipment"), 200), example(t, "partial"))
}

func TestOptimizeValidation(t *testing.T) {
	mux := newMux(nil, 1)
	sample := string(example(t, "shipment"))
	for _, tt := range []struct{ name, from, to, code string }{
		{"no confirmation", "true", "false", "INVALID_REQUEST"},
		{"duplicate ID", `"B"`, `"A"`, "INVALID_REQUEST"},
		{"overweight", ": 6", ": 11", "PACKAGE_EXCEEDS_CAPACITY"},
		{"fractional gram", ": 6", ": 6.000000000000000001", "INVALID_REQUEST"},
		{"string weight", ": 6", `: "6"`, "INVALID_REQUEST"},
		{"zero", ": 6", ": 0", "INVALID_REQUEST"},
		{"bad capacity", ": 10", ": 31", "INVALID_REQUEST"},
		{"unknown field", "compatible", "confirmed", "INVALID_REQUEST"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			body := strings.Replace(sample, tt.from, tt.to, 1)
			got := postJSON(t, mux, "/optimize", []byte(body), 400)
			if !bytes.Contains(got, []byte(tt.code)) {
				t.Errorf("got %s, want %s", got, tt.code)
			}
		})
	}
	postJSON(t, mux, "/optimize", []byte(sample+"{}"), 400)
	postJSON(t, mux, "/optimize", []byte(sample+strings.Repeat(" ", 1<<20)), 413)
	postJSON(t, mux, "/optimize", []byte(`{"compatible":true,"maxParcelWeightKg":10,"packages":[]}`), 400)
}

func TestOptimizePacking(t *testing.T) {
	for _, tt := range []struct {
		name      string
		weights   []float64
		capacity  float64
		count     int
		algorithm string
	}{
		{"exact challenge", []float64{6, 5, 3, 2, 2, 2}, 10, 2, "optimal"},
		{"decimal", []float64{0.1, 0.2}, 0.3, 1, "optimal"},
		{"no consolidation", []float64{6, 6}, 10, 2, "optimal"},
		{"one package", []float64{0.001}, 10, 1, "optimal"},
		{"ten", []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 10, 1, "optimal"},
		{"eleven", []float64{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}, 10, 2, "first_fit_decreasing"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				price := 5000
				if len(tt.weights) == tt.count {
					price = 6000
				}
				fmt.Fprintf(w, `{"carrierName":"DHL","simulated":true,"currency":"SEK","baselineOre":6000,"consolidatedOre":%d}`, price)
			}))
			defer s.Close()
			packages := []map[string]any{}
			ids := map[string]bool{}
			for i, weight := range tt.weights {
				id := fmt.Sprint(i)
				ids[id] = true
				packages = append(packages, map[string]any{"id": id, "weightKg": weight})
			}
			data, err := json.Marshal(map[string]any{"packages": packages, "compatible": true, "maxParcelWeightKg": tt.capacity})
			if err != nil {
				t.Fatal(err)
			}
			var result optimization
			mux := newMux([]CarrierEndpoint{{URL: s.URL, CarrierName: "DHL"}}, 1)
			if err := json.Unmarshal(postJSON(t, mux, "/optimize", data, 200), &result); err != nil {
				t.Fatal(err)
			}
			plan := result.Packing
			if plan.ParcelCount != tt.count || plan.Algorithm != tt.algorithm || plan.Optimal != (tt.algorithm == "optimal") {
				t.Errorf("wrong plan %+v", plan)
			}
			for _, p := range plan.Parcels {
				if p.Weight > tt.capacity {
					t.Error("overloaded parcel")
				}
				for _, id := range p.PackageIDs {
					if !ids[id] {
						t.Errorf("unexpected package %s", id)
					}
					delete(ids, id)
				}
			}
			if len(ids) > 0 {
				t.Errorf("missing packages %v", ids)
			}
			if tt.count == len(tt.weights) && result.Recommendation.Savings != 0 {
				t.Error("expected no savings")
			}
		})
	}
}

func TestOptimizeSharedAdmission(t *testing.T) {
	for _, path := range []string{"/optimize", "/quote"} {
		t.Run(path, func(t *testing.T) {
			s, started, canceled := newPendingCarrier(t)
			mux := newMux([]CarrierEndpoint{{URL: s.URL + "/quote", CarrierName: "DHL", slots: make(chan struct{}, 1)}}, 1)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			other := "/quote"
			body := example(t, "shipment")
			if path == "/quote" {
				other = "/optimize"
				body = []byte(`{"packages":[{"weightKg":1}]}`)
			}
			req := httptest.NewRequestWithContext(ctx, "POST", path, bytes.NewReader(body))
			done := make(chan struct{})
			go func() { defer close(done); mux.ServeHTTP(httptest.NewRecorder(), req) }()
			if !waitForCarrierSignal(t, started, "active request") {
				return
			}
			busy := postJSON(t, mux, other, nil, 503)
			if other == "/optimize" {
				sameJSON(t, busy, example(t, "overloaded"))
			}
			cancel()
			if !waitForCarrierSignal(t, done, "handler exit") || !waitForCarrierSignal(t, canceled, "carrier cancellation") {
				return
			}
			postJSON(t, mux, other, nil, 400)
		})
	}
}

func TestOptimizeQueuedDeadline(t *testing.T) {
	slots := make(chan struct{}, 1)
	slots <- struct{}{}
	mux := newMux([]CarrierEndpoint{{URL: "http://unused.invalid/quote", CarrierName: "DHL", slots: slots}}, 1)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequestWithContext(ctx, "POST", "/optimize", bytes.NewReader(example(t, "shipment"))))
	if w.Code != 504 || len(slots) != 1 {
		t.Errorf("status %d, occupied slots %d", w.Code, len(slots))
	}
}

func TestOptimizeInvalidCarrier(t *testing.T) {
	valid := string(example(t, "ups"))
	for _, body := range []string{"{", valid + "{}", strings.Replace(valid, "UPS", "DHL", 1), strings.Replace(valid, "true", "false", 1), strings.Replace(valid, "SEK", "EUR", 1), strings.Replace(valid, "11500", "21000", 1)} {
		s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte(body)) }))
		mux := newMux([]CarrierEndpoint{{URL: s.URL, CarrierName: "UPS"}}, 1)
		postJSON(t, mux, "/optimize", example(t, "shipment"), 502)
		s.Close()
	}
}

func TestOptimizeSharesCarrierCapacityWithQuotes(t *testing.T) {
	s, started, canceled := newPendingCarrier(t)
	carrier := CarrierEndpoint{URL: s.URL + "/quote", CarrierName: "DHL", slots: make(chan struct{}, 1)}
	mux := newMux([]CarrierEndpoint{carrier}, 2)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	req := httptest.NewRequestWithContext(ctx, "POST", "/quote", strings.NewReader(`{"packages":[{"weightKg":6}]}`))
	done := make(chan struct{})
	go func() { defer close(done); mux.ServeHTTP(httptest.NewRecorder(), req) }()
	if !waitForCarrierSignal(t, started, "active quote") {
		return
	}
	deadline, stop := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer stop()
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequestWithContext(deadline, "POST", "/optimize", bytes.NewReader(example(t, "shipment"))))
	if w.Code != 504 || len(started) > 0 {
		t.Errorf("queued optimization returned %d, extra outbound requests %d", w.Code, len(started))
	}
	cancel()
	if !waitForCarrierSignal(t, done, "active handler exit") {
		return
	}
	waitForCarrierSignal(t, canceled, "active request cancellation")
}

func TestOptimizeLargePrices(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"carrierName":"DHL","simulated":true,"currency":"SEK","baselineOre":10000000000000000,"consolidatedOre":5000000000000000}`))
	}))
	defer s.Close()
	mux := newMux([]CarrierEndpoint{{URL: s.URL, CarrierName: "DHL"}}, 1)
	var result optimization
	if err := json.Unmarshal(postJSON(t, mux, "/optimize", example(t, "shipment"), 200), &result); err != nil {
		t.Fatal(err)
	}
	if result.Recommendation.Percent != 50 {
		t.Errorf("got %v, want 50 percent", result.Recommendation.Percent)
	}
}
