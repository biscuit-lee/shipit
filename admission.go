package main

import (
	"fmt"
	"net/http"
	"os"
	"strconv"

	"shipit/internal/admission"
)

func quoteAdmissionLimit() (int, error) {
	raw, ok := os.LookupEnv("QUOTE_MAX_IN_FLIGHT")
	if !ok {
		return 200, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit < 0 {
		return 0, fmt.Errorf("QUOTE_MAX_IN_FLIGHT must be a non-negative integer")
	}
	return limit, nil
}

// limitConcurrent shares one pool across calls to the returned handler.
// A zero limit disables admission control.
func limitConcurrent(limit int, next http.Handler) http.Handler {
	return admission.New(limit).Wrap(next, rejectQuote)
}

func rejectQuote(w http.ResponseWriter) {
	http.Error(w, "Service overloaded", http.StatusServiceUnavailable)
}
