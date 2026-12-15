package main

import (
	"encoding/json"
	"net/http"
	"time"
)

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

var slots = make(chan struct{}, 50)

func quoteHandler(w http.ResponseWriter, r *http.Request) {

	select {
	case slots <- struct{}{}:
		defer func() {
			<-slots
		}()
	default:
		http.Error(w, "Carrier overloaded", 503)
		return
	}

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

	time.Sleep(300 * time.Millisecond)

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

	mux.HandleFunc("POST /quote", quoteHandler)
	mux.HandleFunc("POST /getQuote", quoteHandler)
	mux.HandleFunc("GET /health", healthHandler)

	return http.ListenAndServe(":8081", mux)
}

func main() {
	if err := StartServer(); err != nil {
		panic(err)
	}
}
