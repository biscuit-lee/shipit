package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchPackingQuote(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST request, got %s", r.Method)
			return
		}

		if r.URL.Path != "/quote" {
			t.Errorf("Expected request to /quote, got %s", r.URL.Path)
			return
		}

		var req QuoteRequest
		err := json.NewDecoder(r.Body).Decode(&req)
		if err != nil {
			t.Errorf("Failed to decode request: %v", err)
			return
		}

		if len(req.Packages) != 2 {
			t.Errorf("Expected 2 packages in request, got %d", len(req.Packages))
			return
		}

		if req.Packages[0].WeightKg != 1.0 || req.Packages[1].WeightKg != 2.0 {
			t.Errorf("Unexpected package weights: %+v", req.Packages)
		}

		json.NewEncoder(w).Encode(QuoteResponse{
			Carrier:    "TestCarrier",
			TotalPrice: 42.0,
		})
	}))
	defer server.Close()

	packages := []Package{
		{WeightKg: 1.0},
		{WeightKg: 2.0},
	}

	res, err := FetchPackingQuote(packages, server.URL+"/quote", context.Background())
	if err != nil {
		t.Fatalf("Failed to fetch packing quote: %v", err)
	}
	if res.TotalPrice != 42 {
		t.Errorf("Expected total price 42, got %f", res.TotalPrice)
	}
	if res.Carrier != "TestCarrier" {
		t.Errorf("Expected carrier 'TestCarrier', got '%s'", res.Carrier)
	}
}

func TestFetchPackingQuoteResponseErrors(t *testing.T) {
	tests := []struct {
		name        string
		status      int
		body        string
		decodeError bool
	}{
		{name: "service unavailable", status: http.StatusServiceUnavailable, body: "unavailable"},
		{name: "malformed JSON", status: http.StatusOK, body: "{invalid", decodeError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			t.Cleanup(server.Close)

			_, err := FetchPackingQuote([]Package{{WeightKg: 1}}, server.URL+"/quote", context.Background())
			if err == nil {
				t.Errorf("Expected an error, got nil")
				return
			}
			if tt.decodeError {
				var syntaxError *json.SyntaxError
				if !errors.As(err, &syntaxError) {
					t.Errorf("Expected JSON syntax error, got %T: %v", err, err)
				}
			} else if !strings.Contains(err.Error(), "503") {
				t.Errorf("Expected error identifying HTTP 503, got %v", err)
			}
		})
	}
}

// The request body is consumed before signaling receipt so the server can
// observe a client disconnect while the handler waits for cancellation.
func newPendingCarrier(t *testing.T) (*httptest.Server, <-chan struct{}, <-chan struct{}) {
	t.Helper()
	started := make(chan struct{}, 1)
	canceled := make(chan struct{}, 1)
	release := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, err := io.Copy(io.Discard, r.Body); err != nil {
			t.Errorf("Failed to read request body: %v", err)
			return
		}
		started <- struct{}{}
		select {
		case <-r.Context().Done():
			canceled <- struct{}{}
		case <-release:
		}
	}))
	t.Cleanup(func() {
		close(release)
		server.Close()
	})
	return server, started, canceled
}

func waitForCarrierSignal(t *testing.T, signal <-chan struct{}, description string) bool {
	t.Helper()
	select {
	case <-signal:
		return true
	case <-time.After(5 * time.Second):
		t.Errorf("Timed out waiting for %s", description)
		return false
	}
}

func TestFetchPackingQuoteTimeout(t *testing.T) {
	server, started, canceled := newPendingCarrier(t)
	result := make(chan error, 1)
	start := time.Now()
	go func() {
		_, err := FetchPackingQuote([]Package{{WeightKg: 1}}, server.URL+"/quote", context.Background())
		result <- err
	}()
	if !waitForCarrierSignal(t, started, "carrier request to start") {
		return
	}

	select {
	case err := <-result:
		var timeoutError net.Error
		if !errors.As(err, &timeoutError) || !timeoutError.Timeout() {
			t.Errorf("Expected HTTP client timeout, got %v", err)
		}
		if elapsed := time.Since(start); elapsed < carrierHTTPClient.Timeout-200*time.Millisecond {
			t.Errorf("Request returned too early: %v (client timeout %v)", elapsed, carrierHTTPClient.Timeout)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("HTTP client did not return within the timeout bound")
		return
	}
	waitForCarrierSignal(t, canceled, "timed-out request cancellation")
}

func TestFetchPackingQuoteCancellation(t *testing.T) {
	server, started, canceled := newPendingCarrier(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := FetchPackingQuote([]Package{{WeightKg: 1}}, server.URL+"/quote", ctx)
		result <- err
	}()
	if !waitForCarrierSignal(t, started, "carrier request to start") {
		return
	}
	cancel()

	select {
	case err := <-result:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("Expected context.Canceled, got %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("Canceled request did not return")
		return
	}
	waitForCarrierSignal(t, canceled, "server request cancellation")
}

func TestFetchAllQuotesConcurrent(t *testing.T) {
	tests := []struct {
		name      string
		statuses  []int
		expected  []QuoteResponse
		expectErr bool
	}{
		{
			name: "all carriers succeed", statuses: []int{200, 200, 200},
			expected: []QuoteResponse{
				{Carrier: "DHL", TotalPrice: 10},
				{Carrier: "PostNord", TotalPrice: 29},
				{Carrier: "UPS", TotalPrice: 37},
			},
		},
		{
			name: "partial carrier failure", statuses: []int{200, 503, 200},
			expected: []QuoteResponse{{Carrier: "DHL", TotalPrice: 10}, {Carrier: "UPS", TotalPrice: 37}},
		},
		{name: "all carriers fail", statuses: []int{503, 503, 503}, expectErr: true},
		{name: "empty carrier list", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responses := []QuoteResponse{
				{Carrier: "DHL", TotalPrice: 10},
				{Carrier: "PostNord", TotalPrice: 29},
				{Carrier: "UPS", TotalPrice: 37},
			}
			endpoints := []CarrierEndpoint{}
			for i, status := range tt.statuses {
				response := responses[i]
				server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if status != http.StatusOK {
						http.Error(w, "Carrier unavailable", status)
						return
					}
					w.Header().Set("Content-Type", "application/json")
					if err := json.NewEncoder(w).Encode(response); err != nil {
						t.Errorf("Failed to encode carrier response: %v", err)
						return
					}
				}))
				t.Cleanup(server.Close)
				endpoints = append(endpoints, CarrierEndpoint{CarrierName: response.Carrier, URL: server.URL + "/quote"})
			}

			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			quotes, err := FetchAllQuotesConcurrent([]Package{{WeightKg: 4}, {WeightKg: 6}}, endpoints, ctx)
			if (err != nil) != tt.expectErr {
				t.Errorf("Expected error: %v, got %v", tt.expectErr, err)
				return
			}
			if len(quotes) != len(tt.expected) {
				t.Errorf("Expected %d quotes, got %d: %+v", len(tt.expected), len(quotes), quotes)
			}
			// Compare counts rather than slice positions: completion order varies.
			counts := make(map[QuoteResponse]int)
			for _, quote := range tt.expected {
				counts[quote]++
			}
			for _, quote := range quotes {
				counts[quote]--
			}
			for quote, count := range counts {
				if count != 0 {
					t.Errorf("Quote %+v has unmatched count %d", quote, count)
				}
			}
		})
	}
}

func TestFetchAllQuotesConcurrentCancellation(t *testing.T) {
	endpoints := []CarrierEndpoint{}
	startedSignals := []<-chan struct{}{}
	canceledSignals := []<-chan struct{}{}
	for _, name := range []string{"DHL", "PostNord", "UPS"} {
		server, started, canceled := newPendingCarrier(t)
		endpoints = append(endpoints, CarrierEndpoint{CarrierName: name, URL: server.URL + "/quote"})
		startedSignals = append(startedSignals, started)
		canceledSignals = append(canceledSignals, canceled)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan struct {
		quotes []QuoteResponse
		err    error
	}, 1)
	go func() {
		quotes, err := FetchAllQuotesConcurrent([]Package{{WeightKg: 1}}, endpoints, ctx)
		result <- struct {
			quotes []QuoteResponse
			err    error
		}{quotes: quotes, err: err}
	}()

	for i, started := range startedSignals {
		if !waitForCarrierSignal(t, started, endpoints[i].CarrierName+" request to start") {
			return
		}
	}
	cancel()

	select {
	case res := <-result:
		if !errors.Is(res.err, context.Canceled) {
			t.Errorf("Expected context.Canceled from aggregation, got %v", res.err)
		}
		if len(res.quotes) != 0 {
			t.Errorf("Expected no quotes from canceled pending requests, got %+v", res.quotes)
		}
	case <-time.After(5 * time.Second):
		t.Errorf("Canceled aggregation did not return")
		return
	}

	for i, canceled := range canceledSignals {
		if !waitForCarrierSignal(t, canceled, endpoints[i].CarrierName+" request cancellation") {
			return
		}
	}
}
