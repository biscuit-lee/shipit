package main

import (
	"testing"
)

func TestNextFit(t *testing.T) {
	tests := []struct {
		name          string
		packages      []Package
		maxWeightKg   float64
		expectErr     bool
		expectedCount int
	}{
		{
			name: "valid packages",
			packages: []Package{
				{WeightKg: 5},
				{WeightKg: 3},
				{WeightKg: 2},
				{WeightKg: 4},
			},
			maxWeightKg:   10,
			expectErr:     false,
			expectedCount: 2,
		},
		{
			name: "package too heavy",
			packages: []Package{
				{WeightKg: 5},
				{WeightKg: 12},
				{WeightKg: 3},
			},
			maxWeightKg:   10,
			expectErr:     true,
			expectedCount: 0,
		},
		{
			name: "negative weight package",
			packages: []Package{
				{WeightKg: 5},
				{WeightKg: -1},
				{WeightKg: 3},
			},
			maxWeightKg:   10,
			expectErr:     true,
			expectedCount: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			containers, err := NextFit(tt.packages, tt.maxWeightKg)

			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				return
			}

			if len(containers) != tt.expectedCount {
				t.Errorf("expected %d containers, got %d", tt.expectedCount, len(containers))
			}
		})
	}
}
