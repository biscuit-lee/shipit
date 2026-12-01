package main

import (
	"errors"
)

type Container struct {
	Packages        []Package
	MaxWeightKg     float64
	CurrentWeightKg float64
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

