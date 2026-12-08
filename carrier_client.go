package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"
)

type CarrierEndpoint struct {
	URL         string
	CarrierName string
}

type QuoteRequest struct {
	Packages []Package `json:"packages"`
}

type QuoteResponse struct {
	Carrier    string  `json:"carrierName"`
	TotalPrice float64 `json:"totalPrice"`
}

type QuoteResult struct {
	QuoteResponse QuoteResponse
	Error         error
}

var carriers = []CarrierEndpoint{
	{URL: "http://localhost:8081/quote", CarrierName: "DHL"},
	{URL: "http://localhost:8082/quote", CarrierName: "PostNord"},
	{URL: "http://localhost:8083/quote", CarrierName: "UPS"},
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
	var quoteReq QuoteRequest
	quoteReq.Packages = packages

	data, err := json.Marshal(quoteReq)
	if err != nil {
		return QuoteResponse{}, err
	}

	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(data))

	if err != nil {
		return QuoteResponse{}, err
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := carrierHTTPClient.Do(req)

	if err != nil {
		return QuoteResponse{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return QuoteResponse{}, fmt.Errorf(
			"unexpected HTTP status: %d", res.StatusCode,
		)
	}

	var quoteResp QuoteResponse
	if err := json.NewDecoder(res.Body).Decode(&quoteResp); err != nil {
		return QuoteResponse{}, err
	}

	return quoteResp, nil
}

func FetchAllQuotes(
	packages []Package,
	carriers []CarrierEndpoint,
	ctx context.Context,
) ([]QuoteResponse, error) {
	quoteResponses := []QuoteResponse{}

	for _, carrier := range carriers {
		res, err := FetchPackingQuote(packages, carrier.URL, ctx)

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

	results := make(chan QuoteResult, len(carriers))

	quotes := []QuoteResponse{}

	for _, carrier := range carriers {

		go func(carrier CarrierEndpoint) {
			res, err := FetchPackingQuote(packages, carrier.URL, ctx)

			if err != nil {
				err = fmt.Errorf("%s: %w", carrier.CarrierName, err)
			}

			results <- QuoteResult{QuoteResponse: res, Error: err}

		}(carrier)
	}

	for range len(carriers) {

		select {
		case result := <-results:
			if result.Error != nil {
				log.Printf("Carrier failed: %v", result.Error)
				continue
			}
			quotes = append(quotes, result.QuoteResponse)

		case <-ctx.Done():
			log.Printf("Aggregation canceled: %v", ctx.Err())
			return nil, ctx.Err()
		}

	}

	if len(quotes) == 0 {
		return nil, fmt.Errorf("No carriers available")
	}

	return quotes, nil
}
