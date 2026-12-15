package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"shipit/internal/comparison"
)

// The public input unit is kg. Retain the decimal digits until conversion so
// fractional grams cannot be rounded away by float64 parsing.
type grams int64

func (g *grams) UnmarshalJSON(data []byte) error {
	invalid := errors.New("expected a positive weight in whole grams")
	raw := string(data)
	exponent := 0
	if i := strings.IndexAny(raw, "eE"); i >= 0 {
		n, err := strconv.ParseInt(raw[i+1:], 10, 32)
		if err != nil {
			return invalid
		}
		exponent = int(n)
		raw = raw[:i]
	}
	whole, fraction, _ := strings.Cut(raw, ".")
	digits := strings.TrimLeft(whole+fraction, "0")
	trimmed := strings.TrimRight(digits, "0")
	zeros := 3 + exponent - len(fraction) + len(digits) - len(trimmed)
	if trimmed == "" || zeros < 0 || len(trimmed)+zeros > 5 {
		return invalid
	}
	value, err := strconv.ParseInt(trimmed+strings.Repeat("0", zeros), 10, 64)
	if err != nil || value <= 0 || value > 30000 {
		return invalid
	}
	*g = grams(value)
	return nil
}

type shipmentPackage struct {
	ID     string `json:"id"`
	Weight grams  `json:"weightKg"`
}

type shipment struct {
	Packages   []shipmentPackage `json:"packages"`
	Capacity   grams             `json:"maxParcelWeightKg"`
	Compatible bool              `json:"compatible"`
}

type parcel struct {
	ID         string   `json:"id"`
	PackageIDs []string `json:"packageIds"`
	Weight     float64  `json:"weightKg"`
	Remaining  float64  `json:"remainingCapacityKg"`
}

type packingPlan struct {
	Algorithm     string   `json:"algorithm"`
	Optimal       bool     `json:"optimal"`
	OriginalCount int      `json:"originalPackageCount"`
	ParcelCount   int      `json:"parcelCount"`
	TotalWeight   float64  `json:"totalWeightKg"`
	Capacity      float64  `json:"maxParcelWeightKg"`
	Parcels       []parcel `json:"parcels"`
}

var packageID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")
var errOverweight = errors.New("package exceeds parcel capacity")

func (s shipment) validate() error {
	if !s.Compatible {
		return errors.New("confirm that all packages can ship together")
	}
	if s.Capacity <= 0 {
		return errors.New("a positive parcel capacity is required")
	}
	if len(s.Packages) < 1 || len(s.Packages) > 1000 {
		return errors.New("provide 1 to 1000 packages")
	}
	seen := make(map[string]bool)
	for _, p := range s.Packages {
		if !packageID.MatchString(p.ID) || seen[p.ID] {
			return errors.New("provide unique package IDs using 1–64 letters, numbers, underscores or hyphens")
		}
		seen[p.ID] = true
		if p.Weight <= 0 {
			return fmt.Errorf("package %s requires a positive weight", p.ID)
		}
		if p.Weight > s.Capacity {
			return fmt.Errorf("%s: %w", p.ID, errOverweight)
		}
	}
	return nil
}

// The packing engine is unit independent. Use whole grams for both operands,
// and restore IDs in input order for packages of equal weight.
func (s shipment) pack() (packingPlan, comparison.Request, error) {
	n := len(s.Packages)
	plan := packingPlan{OriginalCount: n, Capacity: float64(s.Capacity) / 1000, Optimal: n <= 10}
	var req comparison.Request
	packages := make([]Package, n)
	ids := make(map[grams][]string)
	var total grams
	for i, p := range s.Packages {
		packages[i] = Package{WeightKg: float64(p.Weight)}
		ids[p.Weight] = append(ids[p.Weight], p.ID)
		req.Baseline = append(req.Baseline, comparison.Parcel{Grams: int64(p.Weight)})
		total += p.Weight
	}
	plan.TotalWeight = float64(total) / 1000
	var containers []Container
	var err error
	if plan.Optimal {
		plan.Algorithm = "optimal"
		containers, err = OptimalPacking(packages, float64(s.Capacity), PackingOptions{
			SymmetryPruning: true, SortDescending: true, BranchAndBound: true, GreedyUpperBound: true,
		})
	} else {
		plan.Algorithm = "first_fit_decreasing"
		containers, err = FirstFitDecreasing(packages, float64(s.Capacity))
	}
	if err != nil {
		return plan, req, err
	}
	plan.ParcelCount = len(containers)
	for i, c := range containers {
		p := parcel{ID: fmt.Sprintf("P%d", i+1), Weight: c.CurrentWeightKg / 1000, Remaining: c.RemainingCapacity() / 1000}
		for _, item := range c.Packages {
			weight := grams(item.WeightKg)
			p.PackageIDs = append(p.PackageIDs, ids[weight][0])
			ids[weight] = ids[weight][1:]
		}
		plan.Parcels = append(plan.Parcels, p)
		req.Consolidated = append(req.Consolidated, comparison.Parcel{Grams: int64(c.CurrentWeightKg)})
	}
	return plan, req, nil
}
