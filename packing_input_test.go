package main

import (
	"reflect"
	"testing"
)

func TestFirstFitDecreasingPreservesInput(t *testing.T) {
	tests := []struct {
		name        string
		maxWeightKg float64
		expectErr   bool
	}{
		{name: "valid capacity", maxWeightKg: 10},
		{name: "invalid capacity", maxWeightKg: 0, expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packages := []Package{{WeightKg: 4}, {WeightKg: 4}, {WeightKg: 6}, {WeightKg: 6}}
			original := append([]Package(nil), packages...)

			containers, err := FirstFitDecreasing(packages, tt.maxWeightKg)
			if !reflect.DeepEqual(packages, original) {
				t.Errorf("expected input packages unchanged: %v, got %v", original, packages)
			}
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				return
			}
			if !tt.expectErr {
				if len(containers) != 2 {
					t.Errorf("expected 2 containers, got %d", len(containers))
				}
				checkPacking(t, containers, original, tt.maxWeightKg)
			}
		})
	}
}
