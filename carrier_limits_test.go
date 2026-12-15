package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

func TestCarrierLimits(t *testing.T) {
	t.Setenv("DHL_MAX_IN_FLIGHT", "1")
	t.Setenv("POSTNORD_MAX_IN_FLIGHT", "2")
	t.Setenv("UPS_MAX_IN_FLIGHT", "3")
	endpoints, err := configuredCarriers()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]int{"DHL": 1, "PostNord": 2, "UPS": 3}
	if len(endpoints) != len(want) {
		t.Fatalf("got %d carriers", len(endpoints))
	}
	for _, c := range endpoints {
		if got := cap(c.slots); got != want[c.CarrierName] {
			t.Errorf("%s limit = %d, want %d", c.CarrierName, got, want[c.CarrierName])
		}
	}
	for _, value := range []string{"", "0", "-1", "bad"} {
		t.Setenv("UPS_MAX_IN_FLIGHT", value)
		if _, err := configuredCarriers(); err == nil {
			t.Errorf("accepted invalid UPS limit %q", value)
		}
	}
}

func TestCarrierWaitCancellation(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		carrier := CarrierEndpoint{slots: make(chan struct{}, 1)}
		carrier.slots <- struct{}{}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		done := make(chan error, 1)
		go func() {
			_, err := carrier.fetchQuote(nil, ctx)
			done <- err
		}()
		synctest.Wait()
		// Waiting longer than the HTTP timeout must not expire a queued call.
		time.Sleep(3 * time.Second)
		select {
		case err := <-done:
			t.Fatalf("returned before cancellation: %v", err)
		default:
		}
		cancel()
		select {
		case err := <-done:
			if !errors.Is(err, context.Canceled) {
				t.Errorf("got %v, want context.Canceled", err)
			}
		case <-time.After(time.Second):
			t.Fatal("waiter did not exit")
		}
		if len(carrier.slots) != 1 {
			t.Fatal("waiter released the active request's slot")
		}
		<-carrier.slots
		for range 20 {
			if _, err := carrier.fetchQuote(nil, ctx); !errors.Is(err, context.Canceled) || len(carrier.slots) != 0 {
				t.Fatalf("canceled call leaked a slot or returned wrong error: %v", err)
			}
		}
	})
}

func TestQuoteHandlerSharesCarrierLimits(t *testing.T) {
	slowStarted := make(chan struct{}, 2)
	fastStarted := make(chan struct{}, 2)
	release := make(chan struct{})
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slowStarted <- struct{}{}
		select {
		case <-release:
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
		case <-r.Context().Done():
		}
	}))
	defer slow.Close()
	fast := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fastStarted <- struct{}{}
		json.NewEncoder(w).Encode(QuoteResponse{Carrier: "fast"})
	}))
	defer fast.Close()
	endpoints := []CarrierEndpoint{
		{CarrierName: "slow", URL: slow.URL, slots: make(chan struct{}, 1)},
		{CarrierName: "fast", URL: fast.URL, slots: make(chan struct{}, 1)},
	}
	handler := quoteHandler(endpoints)
	responses := make(chan *httptest.ResponseRecorder, 2)
	request := func() {
		req := httptest.NewRequestWithContext(t.Context(), "POST", "/quote", strings.NewReader(`{"packages":[{"weightKg":1}]}`))
		w := httptest.NewRecorder()
		handler(w, req)
		responses <- w
	}
	go request()
	if !waitForCarrierSignal(t, slowStarted, "first slow call") {
		close(release)
		return
	}
	go request()
	for range 2 {
		if !waitForCarrierSignal(t, fastStarted, "independent fast call") {
			close(release)
			return
		}
	}
	if len(slowStarted) != 0 || len(endpoints[0].slots) != 1 {
		t.Error("expected only one active slow call across both requests")
	}
	close(release)
	if !waitForCarrierSignal(t, slowStarted, "queued call after HTTP 503") {
		return
	}
	for range 2 {
		select {
		case w := <-responses:
			var quotes []QuoteResponse
			if err := json.Unmarshal(w.Body.Bytes(), &quotes); err != nil || w.Code != http.StatusOK || len(quotes) != 1 || quotes[0].Carrier != "fast" {
				t.Errorf("expected fast quote only, got %d %s", w.Code, w.Body)
			}
		case <-time.After(5 * time.Second):
			t.Fatal("quote handler did not return")
		}
	}
	for _, c := range endpoints {
		if len(c.slots) != 0 {
			t.Errorf("%s leaked a slot", c.CarrierName)
		}
	}
}

func TestQueuedAggregationDeadline(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		carrier := CarrierEndpoint{slots: make(chan struct{}, 1)}
		carrier.slots <- struct{}{}
		ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
		defer cancel()
		_, err := FetchAllQuotesConcurrent(nil, []CarrierEndpoint{carrier}, ctx)
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("got %v, want deadline exceeded", err)
		}
		synctest.Wait()
		if len(carrier.slots) != 1 {
			t.Error("deadline released another request's slot")
		}
	})
}
