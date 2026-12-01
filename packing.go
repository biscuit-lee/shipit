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

