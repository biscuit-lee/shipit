package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"shipit/internal/admission"
	"shipit/internal/httpjson"
)

type PackingRequest struct {
	Packages  []Package `json:"packages"`
	Capacity  float64   `json:"capacity"`
	Algorithm string    `json:"algorithm"`
}

type PackingResponse struct {
	Algorithm      string      `json:"algorithm"`
	ContainerCount int         `json:"containerCount"`
	Containers     []Container `json:"containers"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Server is healthy")
}

func packageHandler(w http.ResponseWriter, r *http.Request) {
	var req PackingRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1048576)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	httpErr := decoder.Decode(&req)
	if httpErr != nil {
		http.Error(w, httpErr.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Packages) > 10000 {
		http.Error(w, "Too many packages", http.StatusBadRequest)
		return
	}

	var containers []Container
	var err error

	switch req.Algorithm {
	case "first_fit":
		containers, err = FirstFit(req.Packages, req.Capacity)

	case "next_fit":
		containers, err = NextFit(req.Packages, req.Capacity)

	case "first_fit_decreasing":
		containers, err = FirstFitDecreasing(req.Packages, req.Capacity)

	case "optimal":
		if len(req.Packages) > 15 {
			http.Error(w, "Optimal packing supports at most 15 packages",
				http.StatusBadRequest)
			return
		}

		options := PackingOptions{
			SymmetryPruning:  true,
			SortDescending:   true,
			BranchAndBound:   true,
			GreedyUpperBound: true,
		}
		containers, err = OptimalPacking(req.Packages, req.Capacity, options)

	default:
		http.Error(w, "Unsupported algorithm", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	response := PackingResponse{
		Algorithm:      req.Algorithm,
		ContainerCount: len(containers),
		Containers:     containers,
	}

	w.Header().Set("Content-Type", "application/json")
	encodeErr := json.NewEncoder(w).Encode(response)

	if encodeErr != nil {
		markOutcome(r.Context(), "write_error")
	}

}

func shipmentContext(r *http.Request) (context.Context, context.CancelFunc) {
	return context.WithTimeout(r.Context(), 5*time.Second)
}

func quoteHandler(carrierEndpoints []CarrierEndpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var quoteReq QuoteRequest

		ctx, cancel := shipmentContext(r)
		defer cancel()

		err := httpjson.Decode(w, r, &quoteReq)
		if err != nil {
			status := http.StatusBadRequest
			var tooLarge *http.MaxBytesError
			if errors.As(err, &tooLarge) {
				status = http.StatusRequestEntityTooLarge
			}
			http.Error(w, err.Error(), status)
			return
		}
		if len(quoteReq.Packages) > 10000 {
			http.Error(w, "Too many packages", http.StatusBadRequest)
			return
		}

		quoteRes, err := FetchAllQuotesConcurrent(quoteReq.Packages, carrierEndpoints, ctx)
		if errors.Is(err, context.DeadlineExceeded) {
			markOutcome(ctx, "deadline")
		}
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		encodeErr := json.NewEncoder(w).Encode(quoteRes)

		if encodeErr != nil {
			markOutcome(r.Context(), "write_error")
		}
	}
}

func newMux(carriers []CarrierEndpoint, limit int) *http.ServeMux {
	return instrumentedMux(carriers, limit, slog.Default())
}

func instrumentedMux(carriers []CarrierEndpoint, limit int, logger *slog.Logger) *http.ServeMux {
	mux := http.NewServeMux()
	metrics := registerTelemetry(mux, logger)
	registerFrontend(mux)

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /packing", metrics.track("/packing", metrics.admitted("/packing", http.HandlerFunc(packageHandler))))
	pool := admission.New(limit)
	quote := pool.Wrap(metrics.admitted("/quote", quoteHandler(carriers)), rejectQuote)
	mux.Handle("POST /quote", metrics.track("/quote", quote))
	optimize := pool.Wrap(metrics.admitted("/optimize", optimizeHandler(carriers)), func(w http.ResponseWriter) {
		httpjson.Error(w, 503, "OVERLOADED", "Shipit is busy. Please try again later.")
	})
	trackedOptimize := metrics.track("/optimize", optimize)
	mux.HandleFunc("POST /optimize", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		trackedOptimize.ServeHTTP(w, r)
	})

	return mux
}

func StartServer() error {
	carriers, err := configuredCarriers()
	if err != nil {
		return err
	}
	limit, err := quoteAdmissionLimit()
	if err != nil {
		return err
	}
	return http.ListenAndServe(":8080", newMux(carriers, limit))
}
