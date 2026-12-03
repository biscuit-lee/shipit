package main

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

const benchmarkCapacity = 10

type packingBenchmark struct {
	name string
	pack func([]Package, float64) ([]Container, error)
}

func generateBenchmarkPackages(size int) []Package {
	packages := make([]Package, size)
	rng := rand.New(rand.NewSource(42))
	for i := range packages {
		packages[i] = Package{WeightKg: float64(rng.Intn(10) + 1)}
	}
	return packages
}

func optimalPackingBenchmark(name string, options PackingOptions) packingBenchmark {
	return packingBenchmark{
		name: name,
		pack: func(packages []Package, capacity float64) ([]Container, error) {
			return OptimalPacking(packages, capacity, options)
		},
	}
}

func BenchmarkPackingAlgorithms(b *testing.B) {
	greedy := []packingBenchmark{
		{name: "next_fit", pack: NextFit},
		{name: "first_fit", pack: FirstFit},
		{name: "first_fit_decreasing", pack: FirstFitDecreasing},
	}
	groups := []struct {
		name       string
		sizes      []int
		algorithms []packingBenchmark
	}{
		{name: "greedy", sizes: []int{10, 100, 1000, 10000}, algorithms: greedy},
		{
			name: "exact_comparison", sizes: []int{5, 10, 15},
			algorithms: append(slices.Clone(greedy), optimalPackingBenchmark("optimal", PackingOptions{
				SymmetryPruning: true, SortDescending: true, BranchAndBound: true, GreedyUpperBound: true,
			})),
		},
	}

	for _, group := range groups {
		b.Run(group.name, func(b *testing.B) {
			for _, size := range group.sizes {
				packages := generateBenchmarkPackages(size)
				b.Run(fmt.Sprintf("n=%d", size), func(b *testing.B) {
					for _, algorithm := range group.algorithms {
						b.Run(algorithm.name, func(b *testing.B) {
							runPackingBenchmark(b, packages, algorithm.pack, -1)
						})
					}
				})
			}
		})
	}
}

func BenchmarkPackingOptimizations(b *testing.B) {
	configurations := []struct {
		name    string
		options PackingOptions
	}{
		{name: "exhaustive"},
		{name: "branch_and_bound", options: PackingOptions{BranchAndBound: true}},
		{name: "symmetry", options: PackingOptions{BranchAndBound: true, SymmetryPruning: true}},
		{name: "descending", options: PackingOptions{BranchAndBound: true, SymmetryPruning: true, SortDescending: true}},
		{name: "greedy_bound", options: PackingOptions{BranchAndBound: true, SymmetryPruning: true, SortDescending: true, GreedyUpperBound: true}},
	}
	datasets := []struct {
		name         string
		packages     []Package
		ffdChallenge bool
	}{
		{name: "generated_n=5", packages: generateBenchmarkPackages(5)},
		{name: "generated_n=8", packages: generateBenchmarkPackages(8)},
		{name: "generated_n=10", packages: generateBenchmarkPackages(10)},
		{name: "repeated_n=8", packages: []Package{{2}, {2}, {2}, {2}, {2}, {2}, {2}, {2}}},
		{name: "ffd_challenge", packages: []Package{{6}, {5}, {3}, {2}, {2}, {2}}, ffdChallenge: true},
		{name: "ffd_challenge_unsorted", packages: []Package{{2}, {6}, {2}, {5}, {2}, {3}}, ffdChallenge: true},
	}

	for _, dataset := range datasets {
		b.Run(dataset.name, func(b *testing.B) {
			baseline := checkBenchmarkPacking(b, dataset.packages, func(packages []Package, capacity float64) ([]Container, error) {
				return OptimalPacking(packages, capacity, PackingOptions{})
			})
			if dataset.ffdChallenge {
				ffdCount := checkBenchmarkPacking(b, dataset.packages, FirstFitDecreasing)
				if baseline != 2 || ffdCount != 3 {
					b.Fatalf("expected optimal=2 and FFD=3 containers, got optimal=%d and FFD=%d", baseline, ffdCount)
				}
			}
			for _, configuration := range configurations {
				algorithm := optimalPackingBenchmark(configuration.name, configuration.options)
				b.Run(algorithm.name, func(b *testing.B) {
					runPackingBenchmark(b, dataset.packages, algorithm.pack, baseline)
				})
			}
		})
	}
}

func runPackingBenchmark(b *testing.B, packages []Package, pack func([]Package, float64) ([]Container, error), expectedCount int) {
	b.Helper()
	count := checkBenchmarkPacking(b, packages, pack)
	if expectedCount >= 0 && count != expectedCount {
		b.Fatalf("expected %d containers, got %d", expectedCount, count)
	}
	b.ReportAllocs()
	for b.Loop() {
		_, err := pack(packages, benchmarkCapacity)
		if err != nil {
			b.Fatal(err)
		}
	}
	b.ReportMetric(float64(count), "containers/op")
}

func checkBenchmarkPacking(b *testing.B, packages []Package, pack func([]Package, float64) ([]Container, error)) int {
	b.Helper()
	original := slices.Clone(packages)
	containers, err := pack(packages, benchmarkCapacity)
	if err != nil {
		b.Fatal(err)
	}
	if !slices.Equal(packages, original) {
		b.Fatal("packing modified the input packages")
	}
	counts := make(map[Package]int)
	for _, pkg := range original {
		counts[pkg]++
	}
	for i, container := range containers {
		if container.MaxWeightKg != benchmarkCapacity || len(container.Packages) == 0 {
			b.Fatalf("container %d has invalid capacity or no packages", i)
		}
		var weight float64
		for _, pkg := range container.Packages {
			weight += pkg.WeightKg
			counts[pkg]--
		}
		if weight > benchmarkCapacity || weight != container.CurrentWeightKg {
			b.Fatalf("container %d has invalid weight: sum=%v, recorded=%v", i, weight, container.CurrentWeightKg)
		}
	}
	for pkg, count := range counts {
		if count != 0 {
			b.Fatalf("package %v has unmatched count %d", pkg, count)
		}
	}
	return len(containers)
}
