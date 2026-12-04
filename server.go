package main

import (
	"encoding/json"
	"fmt"
	"net/http"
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

	httpErr := json.NewDecoder(r.Body).Decode(&req)
	if httpErr != nil {
		http.Error(w, httpErr.Error(), http.StatusBadRequest)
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
	json.NewEncoder(w).Encode(response)

}

func StartServer() error {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /packing", packageHandler)

	return http.ListenAndServe(":8080", mux)
}
