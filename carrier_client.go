package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"shipit/internal/httpjson"
)

type CarrierEndpoint struct {
	URL         string
	CarrierName string
	slots       chan struct{}
}

type QuoteRequest struct {
	Packages []Package `json:"packages"`
}

type QuoteResponse struct {
	Carrier    string  `json:"carrierName"`
	TotalPrice float64 `json:"totalPrice"`
}

func configuredCarriers() ([]CarrierEndpoint, error) {
	var carriers []CarrierEndpoint
	for _, c := range []struct {
		name, origin string
		limit        int
	}{
		{"DHL", "http://localhost:8081", 50},
		{"PostNord", "http://localhost:8082", 200},
		{"UPS", "http://localhost:8083", 200},
	} {
		endpointURL, err := carrierQuoteURL(c.name, c.origin)
		if err != nil {
			return nil, err
		}
		key := strings.ToUpper(c.name) + "_MAX_IN_FLIGHT"
		if raw, ok := os.LookupEnv(key); ok {
			limit, err := strconv.Atoi(raw)
			if err != nil || limit <= 0 {
				return nil, fmt.Errorf("%s must be a positive integer", key)
			}
			c.limit = limit
		}
		carriers = append(carriers, CarrierEndpoint{CarrierName: c.name, URL: endpointURL, slots: make(chan struct{}, c.limit)})
	}
	return carriers, nil
}

var carrierHTTPClient = &http.Client{
	Timeout: 2 * time.Second,
}

func CheckServerHealth() error {
	res, err := http.Get("http://localhost:8080/health")

	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("expected status code %d, got %d", http.StatusOK, res.StatusCode)
	}

	return nil
}

func FetchPackingQuote(packages []Package, url string, ctx context.Context) (QuoteResponse, error) {
	return (CarrierEndpoint{URL: url}).fetchQuote(packages, ctx)
}

func postCarrier(ctx context.Context, url string, payload, response any) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))

	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	if obs := observe(ctx); obs != nil {
		req.Header.Set("X-Request-ID", obs.id)
	}

	res, err := carrierHTTPClient.Do(req)

	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return fmt.Errorf(
			"unexpected HTTP status: %d", res.StatusCode,
		)
	}

	if quote, ok := response.(*QuoteResponse); ok {
		// Legacy carriers may supply additional fields.
		return json.NewDecoder(res.Body).Decode(quote)
	}
	return httpjson.DecodeOne(res.Body, response)
}

// Waiting uses the aggregation context. The HTTP client's two-second timeout
// starts in Do, after admission. Endpoint copies share the same channel.
func (carrier CarrierEndpoint) call(ctx context.Context, url string, body, response any) error {
	obs := observe(ctx)
	started := time.Now()
	if carrier.slots != nil {
		select {
		case carrier.slots <- struct{}{}:
			defer func() { <-carrier.slots }()
		case <-ctx.Done():
			// Record the interrupted wait before returning the context error below.
		}
	}
	if obs != nil {
		obs.metrics.wait.WithLabelValues(carrier.CarrierName).Observe(time.Since(started).Seconds())
	}
	// Both select cases can be ready when a slot opens during cancellation.
	if err := ctx.Err(); err != nil {
		return err
	}
	if obs != nil {
		active := obs.metrics.outbound.WithLabelValues(carrier.CarrierName)
		active.Inc()
		defer active.Dec()
	}
	return postCarrier(ctx, url, body, response)
}

func (carrier CarrierEndpoint) fetchQuote(packages []Package, ctx context.Context) (QuoteResponse, error) {
	var response QuoteResponse
	if err := carrier.call(ctx, carrier.URL, QuoteRequest{Packages: packages}, &response); err != nil {
		return QuoteResponse{}, err
	}
	return response, nil
}

func FetchAllQuotes(
	packages []Package,
	carriers []CarrierEndpoint,
	ctx context.Context,
) ([]QuoteResponse, error) {
	quoteResponses := []QuoteResponse{}

	for _, carrier := range carriers {
		res, err := carrier.fetchQuote(packages, ctx)

		if err != nil {
			return nil, fmt.Errorf("%s: %w", carrier.CarrierName, err)
		}

		quoteResponses = append(quoteResponses, res)
	}

	return quoteResponses, nil
}

func FetchAllQuotesConcurrent(
	packages []Package,
	carriers []CarrierEndpoint,
	ctx context.Context,
) ([]QuoteResponse, error) {

	quotes, _, err := collectCarriers(ctx, carriers, "quote", func(c CarrierEndpoint) (QuoteResponse, error) {
		return c.fetchQuote(packages, ctx)
	})
	return quotes, err
}

// Each worker can deliver its result even if the caller has already canceled.
func collectCarriers[T any](ctx context.Context, carriers []CarrierEndpoint, operation string, fetch func(CarrierEndpoint) (T, error)) ([]T, []string, error) {
	type result struct {
		name  string
		value T
		err   error
	}
	results := make(chan result, len(carriers))
	for _, c := range carriers {
		go func() {
			start := time.Now()
			value, err := fetch(c)
			if obs := observe(ctx); obs != nil {
				obs.carrierResult(ctx, c.CarrierName, operation, time.Since(start), err)
			}
			results <- result{c.CarrierName, value, err}
		}()
	}
	var quotes []T
	missing := []string{}
	for range carriers {
		select {
		case res := <-results:
			if res.err != nil {
				missing = append(missing, res.name)
				continue
			}
			quotes = append(quotes, res.value)
		case <-ctx.Done():
			return nil, nil, ctx.Err()
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}
	if len(quotes) == 0 {
		return nil, missing, fmt.Errorf("No carriers available")
	}
	if len(missing) > 0 {
		markOutcome(ctx, "partial")
	}
	return quotes, missing, nil
}
