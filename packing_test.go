package main

import (
	"fmt"
	"reflect"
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

			if !tt.expectErr {
				checkPacking(t, containers, tt.packages, tt.maxWeightKg)
			}

			if len(containers) != tt.expectedCount {
				t.Errorf("expected %d containers, got %d", tt.expectedCount, len(containers))
			}
		})
	}
}

func TestRemainingCapacity(t *testing.T) {
	tests := []struct {
		name          string
		currentWeight float64
		expect        float64
	}{
		{name: "empty container", currentWeight: 0, expect: 10},
		{name: "partially filled container", currentWeight: 4, expect: 6},
		{name: "full container", currentWeight: 10, expect: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := Container{MaxWeightKg: 10, CurrentWeightKg: tt.currentWeight}
			remaining := container.RemainingCapacity()
			if remaining != tt.expect {
				t.Errorf("expected remaining capacity %v, got %v", tt.expect, remaining)
			}
		})
	}
}

func TestCanFit(t *testing.T) {
	tests := []struct {
		name   string
		weight float64
		expect bool
	}{
		{name: "smaller package", weight: 3, expect: true},
		{name: "exact fit", weight: 6, expect: true},
		{name: "overweight package", weight: 7, expect: false},
		{name: "zero weight", weight: 0, expect: false},
		{name: "negative weight", weight: -1, expect: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := Container{Packages: []Package{{WeightKg: 4}}, MaxWeightKg: 10, CurrentWeightKg: 4}
			canFit := container.CanFit(Package{WeightKg: tt.weight})
			if canFit != tt.expect {
				t.Errorf("expected can fit %v, got %v", tt.expect, canFit)
			}
		})
	}
}

func TestAddPackage(t *testing.T) {
	tests := []struct {
		name           string
		weight         float64
		expectErr      bool
		expectedWeight float64
		expectedCount  int
	}{
		{name: "valid package", weight: 3, expectedWeight: 7, expectedCount: 2},
		{name: "exact fit", weight: 6, expectedWeight: 10, expectedCount: 2},
		{name: "overweight package", weight: 7, expectErr: true, expectedWeight: 4, expectedCount: 1},
		{name: "zero weight", weight: 0, expectErr: true, expectedWeight: 4, expectedCount: 1},
		{name: "negative weight", weight: -1, expectErr: true, expectedWeight: 4, expectedCount: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := Container{Packages: []Package{{WeightKg: 4}}, MaxWeightKg: 10, CurrentWeightKg: 4}
			err := container.AddPackage(Package{WeightKg: tt.weight})
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				return
			}
			if container.CurrentWeightKg != tt.expectedWeight {
				t.Errorf("expected weight %v, got %v", tt.expectedWeight, container.CurrentWeightKg)
			}
			if len(container.Packages) != tt.expectedCount {
				t.Errorf("expected %d packages, got %d", tt.expectedCount, len(container.Packages))
			}
			expectedPackages := []Package{{WeightKg: 4}}
			if !tt.expectErr {
				expectedPackages = append(expectedPackages, Package{WeightKg: tt.weight})
			}
			if !reflect.DeepEqual(container.Packages, expectedPackages) {
				t.Errorf("expected packages %v, got %v", expectedPackages, container.Packages)
			}
			if container.MaxWeightKg != 10 {
				t.Errorf("expected capacity 10, got %v", container.MaxWeightKg)
			}
		})
	}
}

func TestRemoveLastPackage(t *testing.T) {
	tests := []struct {
		name             string
		packages         []Package
		currentWeight    float64
		expectErr        bool
		expectedPackages []Package
		expectedWeight   float64
	}{
		{
			name: "remove last of multiple packages", packages: []Package{{WeightKg: 4}, {WeightKg: 3}},
			currentWeight: 7, expectedPackages: []Package{{WeightKg: 4}}, expectedWeight: 4,
		},
		{name: "remove only package", packages: []Package{{WeightKg: 4}}, currentWeight: 4},
		{name: "empty container", packages: []Package{}, expectErr: true},
		{name: "nil packages", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			container := Container{Packages: tt.packages, MaxWeightKg: 10, CurrentWeightKg: tt.currentWeight}
			err := container.RemoveLastPackage()
			if (err != nil) != tt.expectErr {
				t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
				return
			}
			if container.CurrentWeightKg != tt.expectedWeight {
				t.Errorf("expected weight %v, got %v", tt.expectedWeight, container.CurrentWeightKg)
			}
			if len(container.Packages) != len(tt.expectedPackages) {
				t.Errorf("expected packages %v, got %v", tt.expectedPackages, container.Packages)
			} else {
				for i, pkg := range tt.expectedPackages {
					if container.Packages[i] != pkg {
						t.Errorf("expected package %v at index %d, got %v", pkg, i, container.Packages[i])
					}
				}
			}
			if container.MaxWeightKg != 10 {
				t.Errorf("expected capacity 10, got %v", container.MaxWeightKg)
			}
		})
	}
}

func TestPackingEdgeCases(t *testing.T) {
	algorithms := []struct {
		name string
		pack func([]Package, float64) ([]Container, error)
	}{
		{name: "next fit", pack: NextFit},
		{name: "first fit", pack: FirstFit},
		{name: "first fit decreasing", pack: FirstFitDecreasing},
	}
	tests := []struct {
		name          string
		packages      []Package
		maxWeightKg   float64
		expectErr     bool
		expectedCount int
	}{
		{name: "empty input", packages: []Package{}, maxWeightKg: 10},
		{name: "nil input", maxWeightKg: 10},
		{name: "exact capacity", packages: []Package{{WeightKg: 10}}, maxWeightKg: 10, expectedCount: 1},
		{name: "zero capacity", maxWeightKg: 0, expectErr: true},
		{name: "negative capacity", maxWeightKg: -1, expectErr: true},
		{name: "zero weight", packages: []Package{{WeightKg: 4}, {WeightKg: 0}}, maxWeightKg: 10, expectErr: true},
		{name: "negative weight", packages: []Package{{WeightKg: 4}, {WeightKg: -1}}, maxWeightKg: 10, expectErr: true},
		{name: "overweight package", packages: []Package{{WeightKg: 4}, {WeightKg: 11}}, maxWeightKg: 10, expectErr: true},
	}

	for _, algorithm := range algorithms {
		t.Run(algorithm.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					packages := append([]Package(nil), tt.packages...)
					containers, err := algorithm.pack(packages, tt.maxWeightKg)
					if (err != nil) != tt.expectErr {
						t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
						return
					}
					if len(containers) != tt.expectedCount {
						t.Errorf("expected %d containers, got %d", tt.expectedCount, len(containers))
					}
					if !tt.expectErr {
						checkPacking(t, containers, tt.packages, tt.maxWeightKg)
					}
				})
			}
		})
	}
}

func TestPackingStrategies(t *testing.T) {
	tests := []struct {
		name             string
		pack             func([]Package, float64) ([]Container, error)
		packages         []Package
		expectedPackages [][]Package
	}{
		{
			name: "next fit only uses current container", pack: NextFit,
			packages:         []Package{{WeightKg: 6}, {WeightKg: 6}, {WeightKg: 4}, {WeightKg: 4}},
			expectedPackages: [][]Package{{{WeightKg: 6}}, {{WeightKg: 6}, {WeightKg: 4}}, {{WeightKg: 4}}},
		},
		{
			name: "first fit revisits earlier containers", pack: FirstFit,
			packages:         []Package{{WeightKg: 6}, {WeightKg: 6}, {WeightKg: 4}, {WeightKg: 4}},
			expectedPackages: [][]Package{{{WeightKg: 6}, {WeightKg: 4}}, {{WeightKg: 6}, {WeightKg: 4}}},
		},
		{
			name: "first fit preserves processing order", pack: FirstFit,
			packages:         []Package{{WeightKg: 4}, {WeightKg: 4}, {WeightKg: 6}, {WeightKg: 6}},
			expectedPackages: [][]Package{{{WeightKg: 4}, {WeightKg: 4}}, {{WeightKg: 6}}, {{WeightKg: 6}}},
		},
		{
			name: "first fit decreasing processes heavier packages first", pack: FirstFitDecreasing,
			packages:         []Package{{WeightKg: 4}, {WeightKg: 4}, {WeightKg: 6}, {WeightKg: 6}},
			expectedPackages: [][]Package{{{WeightKg: 6}, {WeightKg: 4}}, {{WeightKg: 6}, {WeightKg: 4}}},
		},
		{
			name: "first fit decreasing can use more than the minimum", pack: FirstFitDecreasing,
			packages:         []Package{{WeightKg: 6}, {WeightKg: 5}, {WeightKg: 3}, {WeightKg: 2}, {WeightKg: 2}, {WeightKg: 2}},
			expectedPackages: [][]Package{{{WeightKg: 6}, {WeightKg: 3}}, {{WeightKg: 5}, {WeightKg: 2}, {WeightKg: 2}}, {{WeightKg: 2}}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			packages := append([]Package(nil), tt.packages...)
			containers, err := tt.pack(packages, 10)
			if err != nil {
				t.Errorf("expected no error, got %v", err)
				return
			}
			checkPacking(t, containers, tt.packages, 10)
			if len(containers) != len(tt.expectedPackages) {
				t.Errorf("expected %d containers, got %d", len(tt.expectedPackages), len(containers))
				return
			}
			for i, expected := range tt.expectedPackages {
				if !reflect.DeepEqual(containers[i].Packages, expected) {
					t.Errorf("container %d: expected packages %v, got %v", i, expected, containers[i].Packages)
				}
			}
		})
	}
}

func TestOptimalPacking(t *testing.T) {
	optionTests := []struct {
		name    string
		options PackingOptions
	}{}
	for _, symmetry := range []bool{false, true} {
		for _, descending := range []bool{false, true} {
			for _, bound := range []bool{false, true} {
				for _, greedy := range []bool{false, true} {
					optionTests = append(optionTests, struct {
						name    string
						options PackingOptions
					}{
						name: fmt.Sprintf("symmetry=%t/sort=%t/bound=%t/greedy=%t", symmetry, descending, bound, greedy),
						options: PackingOptions{
							SymmetryPruning: symmetry, SortDescending: descending,
							BranchAndBound: bound, GreedyUpperBound: greedy,
						},
					})
				}
			}
		}
	}

	tests := []struct {
		name          string
		packages      []Package
		maxWeightKg   float64
		expectErr     bool
		expectedCount int
	}{
		{name: "empty input", packages: []Package{}, maxWeightKg: 10},
		{name: "nil input", maxWeightKg: 10},
		{name: "exact capacity", packages: []Package{{WeightKg: 10}}, maxWeightKg: 10, expectedCount: 1},
		{name: "separate containers", packages: []Package{{WeightKg: 6}, {WeightKg: 6}}, maxWeightKg: 10, expectedCount: 2},
		{
			name:        "improves on first fit decreasing",
			packages:    []Package{{WeightKg: 6}, {WeightKg: 5}, {WeightKg: 3}, {WeightKg: 2}, {WeightKg: 2}, {WeightKg: 2}},
			maxWeightKg: 10, expectedCount: 2,
		},
		{
			name:        "unsorted input stays unchanged",
			packages:    []Package{{WeightKg: 2}, {WeightKg: 6}, {WeightKg: 2}, {WeightKg: 5}, {WeightKg: 2}, {WeightKg: 3}},
			maxWeightKg: 10, expectedCount: 2,
		},
		{name: "zero capacity", maxWeightKg: 0, expectErr: true},
		{name: "negative capacity", maxWeightKg: -1, expectErr: true},
		{name: "zero weight", packages: []Package{{WeightKg: 4}, {WeightKg: 0}}, maxWeightKg: 10, expectErr: true},
		{name: "negative weight", packages: []Package{{WeightKg: 4}, {WeightKg: -1}}, maxWeightKg: 10, expectErr: true},
		{name: "overweight package", packages: []Package{{WeightKg: 4}, {WeightKg: 11}}, maxWeightKg: 10, expectErr: true},
	}

	for _, option := range optionTests {
		t.Run(option.name, func(t *testing.T) {
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					var packages []Package
					if tt.packages != nil {
						packages = make([]Package, len(tt.packages))
						copy(packages, tt.packages)
					}
					containers, err := OptimalPacking(packages, tt.maxWeightKg, option.options)
					if !reflect.DeepEqual(packages, tt.packages) {
						t.Errorf("expected input packages unchanged: %v, got %v", tt.packages, packages)
					}
					if (err != nil) != tt.expectErr {
						t.Errorf("expected error: %v, got: %v", tt.expectErr, err)
						return
					}
					if len(containers) != tt.expectedCount {
						t.Errorf("expected %d containers, got %d", tt.expectedCount, len(containers))
					}
					if !tt.expectErr {
						checkPacking(t, containers, tt.packages, tt.maxWeightKg)
					}
				})
			}
		})
	}
}

func TestCopyContainers(t *testing.T) {
	tests := []struct {
		name       string
		containers []Container
	}{
		{name: "nil input"},
		{name: "empty input", containers: []Container{}},
		{
			name: "multiple containers",
			containers: []Container{
				{Packages: []Package{{WeightKg: 4}, {WeightKg: 3}}, MaxWeightKg: 10, CurrentWeightKg: 7},
				{Packages: []Package{{WeightKg: 6}}, MaxWeightKg: 10, CurrentWeightKg: 6},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clone := CopyContainers(tt.containers)
			if len(clone) != len(tt.containers) {
				t.Errorf("expected %d containers, got %d", len(tt.containers), len(clone))
				return
			}
			for i, original := range tt.containers {
				if !reflect.DeepEqual(clone[i], original) {
					t.Errorf("container %d: expected %v, got %v", i, original, clone[i])
				}
			}
			if len(clone) == 0 {
				return
			}
			for i := range clone {
				original := tt.containers[i]
				originalPackage := original.Packages[0]
				clone[i].MaxWeightKg = 20
				clone[i].CurrentWeightKg = 1
				clone[i].Packages[0].WeightKg = 1
				if tt.containers[i].MaxWeightKg != original.MaxWeightKg || tt.containers[i].CurrentWeightKg != original.CurrentWeightKg {
					t.Errorf("changing copied container %d changed the original", i)
				}
				if tt.containers[i].Packages[0] != originalPackage {
					t.Errorf("changing copied package in container %d changed the original", i)
				}

				tt.containers[i].MaxWeightKg = 30
				tt.containers[i].CurrentWeightKg = 2
				tt.containers[i].Packages[0].WeightKg = 2
				if clone[i].MaxWeightKg != 20 || clone[i].CurrentWeightKg != 1 || clone[i].Packages[0].WeightKg != 1 {
					t.Errorf("changing original container %d changed the copy", i)
				}
			}
		})
	}
}

func checkPacking(t *testing.T, containers []Container, packages []Package, maxWeightKg float64) {
	t.Helper()
	expectedCounts := make(map[Package]int)
	for _, pkg := range packages {
		expectedCounts[pkg]++
	}
	actualCounts := make(map[Package]int)
	for i, container := range containers {
		if container.MaxWeightKg != maxWeightKg {
			t.Errorf("container %d: expected capacity %v, got %v", i, maxWeightKg, container.MaxWeightKg)
		}
		if len(container.Packages) == 0 {
			t.Errorf("container %d is empty", i)
		}
		var weight float64
		for _, pkg := range container.Packages {
			weight += pkg.WeightKg
			actualCounts[pkg]++
		}
		if container.CurrentWeightKg != weight {
			t.Errorf("container %d: expected recorded weight %v, got %v", i, weight, container.CurrentWeightKg)
		}
		if weight > maxWeightKg {
			t.Errorf("container %d: weight %v exceeds capacity %v", i, weight, maxWeightKg)
		}
	}
	if !reflect.DeepEqual(actualCounts, expectedCounts) {
		t.Errorf("expected package counts %v, got %v", expectedCounts, actualCounts)
	}
}
