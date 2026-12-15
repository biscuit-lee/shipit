// Package rates implements fictional SEK prices for the comparison mocks.
package rates

import (
	"encoding/json"
	"net/http"
	"time"

	"shipit/internal/comparison"
	"shipit/internal/httpjson"
)

func totalGrams(parcels []comparison.Parcel) int64 {
	if len(parcels) == 0 || len(parcels) > 1000 {
		return 0
	}
	var total int64
	for _, p := range parcels {
		if p.Grams < 1 || p.Grams > 30000 {
			return 0
		}
		total += p.Grams
	}
	return total
}

// Compare charges the parcel fee per parcel and rounds the weight fee once.
func Compare(name string, baseOre, rateOrePerKg int64, delay time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req comparison.Request
		if !httpjson.Read(w, r, &req) {
			return
		}
		grams := totalGrams(req.Baseline)
		if grams == 0 || grams != totalGrams(req.Consolidated) || len(req.Consolidated) > len(req.Baseline) {
			httpjson.Error(w, 400, "INVALID_REQUEST", "Expected valid scenarios with equal weight and no extra parcels.")
			return
		}
		select {
		case <-r.Context().Done():
			return
		case <-time.After(delay):
		}
		weightFee := (grams*rateOrePerKg + 500) / 1000
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(comparison.Response{
			Simulated: true, Currency: "SEK", Carrier: name,
			Baseline:     int64(len(req.Baseline))*baseOre + weightFee,
			Consolidated: int64(len(req.Consolidated))*baseOre + weightFee,
		})
	}
}
