package main

import (
	"errors"
	"fmt"
	"sort"
)

type Container struct {
	Packages        []Package
	MaxWeightKg     float64
	CurrentWeightKg float64
}

type PackingOptions struct {
	SymmetryPruning  bool
	SortDescending   bool
	BranchAndBound   bool
	GreedyUpperBound bool
}

func (c Container) RemainingCapacity() float64 {
	return c.MaxWeightKg - c.CurrentWeightKg
}

func (c Container) CanFit(pkg Package) bool {
	if pkg.WeightKg <= c.RemainingCapacity() && pkg.WeightKg > 0 {
		return true
	}
	return false
}

func (c *Container) AddPackage(pkg Package) error {
	if c.CanFit(pkg) {
		c.Packages = append(c.Packages, pkg)
		c.CurrentWeightKg += pkg.WeightKg
		return nil
	} else {
		return errors.New("Package is too big for container")
	}
}

func (c *Container) RemoveLastPackage() error {

	if len(c.Packages) <= 0 {
		return errors.New("Cannot Remove From Empty Container")
	}

	lastEle := c.Packages[len(c.Packages)-1]
	c.Packages = c.Packages[:len(c.Packages)-1]

	c.CurrentWeightKg -= lastEle.WeightKg
	return nil
}

func NextFit(packages []Package, maxWeightKg float64) ([]Container, error) {

	if maxWeightKg <= 0 {
		return nil, errors.New("Max weight must be greater than 0")
	}

	currentContainer := Container{MaxWeightKg: maxWeightKg}
	containers := []Container{}
	for _, pkg := range packages {

		if pkg.WeightKg > maxWeightKg || pkg.WeightKg <= 0 {
			return nil, errors.New("Package weight is invalid")
		}

		if !currentContainer.CanFit(pkg) {
			containers = append(containers, currentContainer)
			currentContainer = Container{MaxWeightKg: maxWeightKg}
		}

		currentContainer.AddPackage(pkg)
	}

	if len(currentContainer.Packages) > 0 {
		containers = append(containers, currentContainer)
	}

	return containers, nil
}

func FirstFit(packages []Package, maxWeightKg float64) ([]Container, error) {

	containers := []Container{}

	if maxWeightKg <= 0 {
		return nil, errors.New("container capacity must be positive")
	}

	for _, pkg := range packages {
		if pkg.WeightKg <= 0 || pkg.WeightKg > maxWeightKg {
			return nil, errors.New("Invalid Package Size")
		}
		placed := false
		for indx, ctnr := range containers {
			if ctnr.CanFit(pkg) {
				err := containers[indx].AddPackage(pkg)
				if err != nil {
					return nil, err
				}
				placed = true
				break
			}
		}
		if !placed {
			newContainer := Container{MaxWeightKg: maxWeightKg}
			err := newContainer.AddPackage(pkg)
			if err != nil {
				return nil, err
			}
			containers = append(containers, newContainer)

		}
	}
	return containers, nil
}

func FirstFitDecreasing(packages []Package, maxWeightKg float64) ([]Container, error) {

	sort.Slice(packages, func(i, j int) bool {
		return packages[i].WeightKg > packages[j].WeightKg
	})

	return FirstFit(packages, maxWeightKg)
}

func OptimalPacking(packages []Package, maxWeightKg float64, options PackingOptions) ([]Container, error) {

	// Sort package in descending order before processing
	clonePackages := make([]Package, len(packages))
	copy(clonePackages, packages)

	if options.SortDescending {
		sort.Slice(clonePackages, func(i, j int) bool {
			return clonePackages[i].WeightKg > clonePackages[j].WeightKg
		})
	}

	if maxWeightKg <= 0 {
		return nil, errors.New("container capacity must be positive")
	}

	for _, pkg := range packages {
		if pkg.WeightKg <= 0 || pkg.WeightKg > maxWeightKg {
			return nil, errors.New("Invalid Package Size")
		}
	}

	// Use greedy algorithm to find local optimal first before the backtracking
	var best []Container
	if options.GreedyUpperBound {
		var err error
		best, err = FirstFit(clonePackages, maxWeightKg)
		if err != nil {
			return nil, err
		}
	}

	containers := []Container{}
	dfs(0, containers, clonePackages, maxWeightKg, &best, options)

	return best, nil
}

func dfs(pkgIndx int, containers []Container, packages []Package, maxWeight float64, best *[]Container, options PackingOptions) {

	// Branch and bound pruning
	if options.BranchAndBound {
		if len(containers) >= len(*best) && *best != nil {
			return
		}
	}
	// Base case
	if pkgIndx == len(packages) {

		if len(*best) > len(containers) || len(*best) == 0 {
			*best = CopyContainers(containers)
		}

		fmt.Println("Valid arrangement:")

		for i, c := range containers {
			fmt.Printf("Container %d: %+v\n", i+1, c)
		}

		fmt.Println()
		return
	}

	pkg := packages[pkgIndx]
	seen := make(map[float64]bool)

	for indx := 0; indx < len(containers); indx++ {
		if options.SymmetryPruning {
			if seen[containers[indx].CurrentWeightKg] == true {
				continue
			}

			seen[containers[indx].CurrentWeightKg] = true
		}

		if containers[indx].CanFit(pkg) {
			containers[indx].AddPackage(pkg)

			dfs(pkgIndx+1, containers, packages, maxWeight, best, options)

			containers[indx].RemoveLastPackage()
		}
	}

	newContainer := Container{MaxWeightKg: maxWeight}
	newContainer.AddPackage(pkg)
	containers = append(containers, newContainer)
	dfs(pkgIndx+1, containers, packages, maxWeight, best, options)
	containers = containers[:len(containers)-1]
}

func CopyContainers(containers []Container) []Container {

	clone := make([]Container, len(containers))

	copy(clone, containers)

	for i := range containers {
		clone[i].Packages = make([]Package, len(containers[i].Packages))

		copy(clone[i].Packages, containers[i].Packages)
	}

	return clone
}
