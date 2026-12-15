package main

import (
	"encoding/json"
	"net/http"
	"time"

	"shipit/internal/admission"
	"shipit/internal/httpjson"
	"shipit/mocks/internal/rates"
)

const delay = 300 * time.Millisecond

type Package struct {
	WeightKg float64 `json:"weightKg"`
}

type QuoteRequest struct {
	Packages []Package `json:"packages"`
}

type QuoteResponse struct {
	CarrierName string  `json:"carrierName"`
	TotalPrice  float64 `json:"totalPrice"`
}

func quoteHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req QuoteRequest
	var res QuoteResponse

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	httpErr := decoder.Decode(&req)

	if httpErr != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if len(req.Packages) > 10000 {
		http.Error(w, "Too many packages", http.StatusBadRequest)
		return
	}

	time.Sleep(delay)

	res.CarrierName = "DHL"
	res.TotalPrice = float64(len(req.Packages)) * 5.0

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)

}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Server is healthy"))
}

func StartServer() error {
	mux := http.NewServeMux()

	pool := admission.New(50)
	quote := pool.Wrap(http.HandlerFunc(quoteHandler), func(w http.ResponseWriter) { http.Error(w, "Carrier overloaded", 503) })
	mux.Handle("POST /quote", quote)
	mux.Handle("POST /getQuote", quote)
	mux.Handle("POST /compare", pool.Wrap(rates.Compare("DHL", 4000, 1200, delay), func(w http.ResponseWriter) { httpjson.Error(w, 503, "OVERLOADED", "Carrier overloaded.") }))
	mux.HandleFunc("GET /health", healthHandler)

	return http.ListenAndServe(":8081", mux)
}

func main() {
	if err := StartServer(); err != nil {
		panic(err)
	}
}
