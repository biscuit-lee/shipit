package main

import (
	"encoding/json"
	"net/http"
	"time"

	"shipit/mocks/internal/rates"
)

const delay = 1 * time.Second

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

	res.CarrierName = "PostNord"
	for _, pkg := range req.Packages {
		res.TotalPrice += 7.0 + pkg.WeightKg*1.5
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(res)

}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Server is healthy"))
}

func StartServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /quote", quoteHandler)
	mux.HandleFunc("POST /compare", rates.Compare("PostNord", 5500, 700, delay))
	mux.HandleFunc("GET /health", healthHandler)

	return http.ListenAndServe(":8082", mux)
}

func main() {
	if err := StartServer(); err != nil {
		panic(err)
	}
}
