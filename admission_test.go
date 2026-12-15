package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestQuoteAdmissionLimit(t *testing.T) {
	for _, tt := range []struct {
		value   string
		want    int
		invalid bool
	}{
		{"0", 0, false}, {"100", 100, false}, {"-1", 0, true}, {"", 0, true}, {"abc", 0, true},
	} {
		t.Setenv("QUOTE_MAX_IN_FLIGHT", tt.value)
		got, err := quoteAdmissionLimit()
		if (err != nil) != tt.invalid || got != tt.want {
			t.Errorf("limit %q: got %d, %v", tt.value, got, err)
		}
	}
}

func TestLimitConcurrent(t *testing.T) {
	for _, tt := range []struct {
		name  string
		limit int
		want  int
	}{
		{"disabled", 0, 204},
		{"two slots", 2, 503},
	} {
		t.Run(tt.name, func(t *testing.T) {
			entered := make(chan struct{}, 2)
			release := make(chan struct{})
			defer close(release)
			handler := limitConcurrent(tt.limit, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/hold" {
					entered <- struct{}{}
					<-release
				}
				w.WriteHeader(http.StatusNoContent)
			}))
			for range 2 {
				go handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/hold", nil))
				if !waitForCarrierSignal(t, entered, "admission") {
					return
				}
			}
			done := make(chan int, 1)
			go func() {
				w := httptest.NewRecorder()
				handler.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
				done <- w.Code
			}()
			select {
			case status := <-done:
				if status != tt.want {
					t.Errorf("third request returned %d, want %d", status, tt.want)
				}
			case <-time.After(time.Second):
				t.Fatal("third request waited for a slot")
			}
		})
	}
}

func TestQuoteOverloadAndCancellation(t *testing.T) {
	carrier, started, canceled := newPendingCarrier(t)
	mux := newMux([]CarrierEndpoint{{URL: carrier.URL, slots: make(chan struct{}, 1)}}, 1)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequestWithContext(ctx, "POST", "/quote", strings.NewReader(`{"packages":[{"weightKg":6}]}`)))
	}()
	if !waitForCarrierSignal(t, started, "active carrier") {
		return
	}
	check := func(method, path string, want int) {
		t.Helper()
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest(method, path, nil))
		if w.Code != want {
			t.Errorf("%s returned %d, want %d", path, w.Code, want)
		}
	}
	check("POST", "/quote", 503)
	check("GET", "/health", 200)
	cancel()
	if !waitForCarrierSignal(t, done, "admission release") || !waitForCarrierSignal(t, canceled, "carrier cancellation") {
		return
	}
	// An empty request should reach validation again after cancellation and after a 400.
	check("POST", "/quote", 400)
	check("POST", "/quote", 400)
}

func TestQuoteInputLimits(t *testing.T) {
	carrier := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"carrierName":"test"}`))
	}))
	defer carrier.Close()
	mux := newMux([]CarrierEndpoint{{URL: carrier.URL}}, 1)
	atLimit := `{"packages":[` + strings.Repeat("{},", 9999) + `{}]}`
	padded := atLimit + strings.Repeat(" ", (1<<20)-len(atLimit))
	for _, tt := range []struct {
		name, body    string
		unknownLength bool
		want          int
	}{
		{"both limits inclusive", padded, false, 200},
		{"known length too large", padded + " ", false, 413},
		{"unknown length too large", padded + " ", true, 413},
		{"too many packages", strings.Replace(atLimit, "[", "[{},", 1), false, 400},
		{"second object", atLimit + "{}", false, 400},
		{"valid after failures", atLimit, false, 200},
	} {
		t.Run(tt.name, func(t *testing.T) {
			r := httptest.NewRequest("POST", "/quote", strings.NewReader(tt.body))
			if tt.unknownLength {
				r.ContentLength = -1
			}
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, r)
			if w.Code != tt.want {
				t.Errorf("got %d, want %d: %s", w.Code, tt.want, w.Body)
			}
		})
	}
}
