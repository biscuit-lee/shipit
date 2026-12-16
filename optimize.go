package main

import (
	"context"
	"encoding/json"
	"errors"
	"math/bits"
	"net/http"
	"sort"
	"strings"

	"shipit/internal/comparison"
	"shipit/internal/httpjson"
)

type carrierEstimate struct {
	Carrier      string `json:"carrier"`
	Baseline     int64  `json:"baselineOre"`
	Consolidated int64  `json:"consolidatedOre"`
	Savings      int64  `json:"savingsOre"`
}

type recommendation struct {
	BaselineCarrier     string  `json:"baselineCarrier"`
	Baseline            int64   `json:"baselineOre"`
	ConsolidatedCarrier string  `json:"consolidatedCarrier"`
	Consolidated        int64   `json:"consolidatedOre"`
	Savings             int64   `json:"savingsOre"`
	Percent             float64 `json:"savingsPercent"`
	Eliminated          int     `json:"parcelsEliminated"`
}

type optimization struct {
	Simulated      bool              `json:"simulated"`
	Currency       string            `json:"currency"`
	Partial        bool              `json:"partial"`
	Missing        []string          `json:"unavailableCarriers"`
	Packing        packingPlan       `json:"packing"`
	Quotes         []carrierEstimate `json:"quotes"`
	Recommendation recommendation    `json:"recommendation"`
}

func (c CarrierEndpoint) compare(ctx context.Context, req comparison.Request) (carrierEstimate, error) {
	var res comparison.Response
	url := strings.TrimSuffix(c.URL, "/quote") + "/compare"
	if err := c.call(ctx, url, req, &res); err != nil {
		return carrierEstimate{}, err
	}
	if !res.Simulated || res.Currency != "SEK" || res.Carrier != c.CarrierName ||
		res.Consolidated <= 0 || res.Baseline < res.Consolidated ||
		(len(req.Baseline) == len(req.Consolidated) && res.Baseline != res.Consolidated) {
		return carrierEstimate{}, errors.New("invalid simulated comparison")
	}
	return carrierEstimate{Carrier: c.CarrierName, Baseline: res.Baseline, Consolidated: res.Consolidated, Savings: res.Baseline - res.Consolidated}, nil
}

func optimize(ctx context.Context, s shipment, carriers []CarrierEndpoint) (optimization, error) {
	if err := ctx.Err(); err != nil {
		return optimization{}, err
	}
	plan, req, err := s.pack()
	if err != nil {
		return optimization{}, err
	}
	if err := ctx.Err(); err != nil {
		return optimization{}, err
	}
	quotes, missing, err := collectCarriers(ctx, carriers, "compare", func(c CarrierEndpoint) (carrierEstimate, error) {
		return c.compare(ctx, req)
	})
	if err != nil {
		return optimization{}, err
	}
	sort.Strings(missing)
	sort.Slice(quotes, func(i, j int) bool {
		a, b := quotes[i], quotes[j]
		if a.Consolidated == b.Consolidated {
			return a.Carrier < b.Carrier
		}
		return a.Consolidated < b.Consolidated
	})
	// Use the cheapest separate shipment across the same responding carriers.
	best, baseline := quotes[0], quotes[0]
	for _, q := range quotes[1:] {
		if q.Baseline < baseline.Baseline || (q.Baseline == baseline.Baseline && q.Carrier < baseline.Carrier) {
			baseline = q
		}
	}
	savings := baseline.Baseline - best.Consolidated
	// Scale in a double-width integer so even int64 carrier totals round safely.
	hi, lo := bits.Mul64(uint64(savings), 10000)
	hundredths, rem := bits.Div64(hi, lo, uint64(baseline.Baseline))
	if rem*2 >= uint64(baseline.Baseline) {
		hundredths++
	}
	return optimization{
		Simulated: true, Currency: "SEK", Partial: len(missing) > 0, Missing: missing, Packing: plan, Quotes: quotes,
		Recommendation: recommendation{
			BaselineCarrier: baseline.Carrier, Baseline: baseline.Baseline,
			ConsolidatedCarrier: best.Carrier, Consolidated: best.Consolidated,
			Savings: savings, Percent: float64(hundredths) / 100, Eliminated: plan.OriginalCount - plan.ParcelCount,
		},
	}, nil
}

func optimizeHandler(carriers []CarrierEndpoint) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := shipmentContext(r)
		defer cancel()
		var s shipment
		if !httpjson.Read(w, r, &s) {
			return
		}
		if err := s.validate(); err != nil {
			code := "INVALID_REQUEST"
			if errors.Is(err, errOverweight) {
				code = "PACKAGE_EXCEEDS_CAPACITY"
			}
			httpjson.Error(w, 400, code, err.Error())
			return
		}
		result, err := optimize(ctx, s, carriers)
		switch ctx.Err() {
		case context.Canceled:
			return
		case context.DeadlineExceeded:
			httpjson.Error(w, 504, "DEADLINE_EXCEEDED", "Shipment comparison timed out.")
			return
		}
		if err != nil {
			httpjson.Error(w, 502, "NO_COMPARISONS", "No simulated carrier comparisons are available.")
			return
		}
		if o := observe(ctx); o != nil {
			o.packages = result.Packing.OriginalCount
			o.parcels = result.Packing.ParcelCount
			o.available = len(result.Quotes)
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(result); err != nil {
			markOutcome(ctx, "write_error")
		}
	}
}
