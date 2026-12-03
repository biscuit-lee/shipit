package main

import (
	"errors"
	"fmt"
)

type Carrier struct {
	Name        string
	BasePrice   float64
	PricePerKg  float64
	MaxWeightKg float64
}

type Package struct {
	WeightKg float64
}

type Quote struct {
	CarrierName string
	TotalPrice  float64
}

func main() {
	pkgs := []Package{
		{WeightKg: 6},
		{WeightKg: 5},
		{WeightKg: 3},
		{WeightKg: 2},
		{WeightKg: 2},
		{WeightKg: 2},
	}
	opt := PackingOptions{
		SymmetryPruning:  true,
		SortDescending:   true,
		BranchAndBound:   true,
		GreedyUpperBound: true,
	}
	containers, err := OptimalPacking(pkgs, 10, opt)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Optimal Containers:")
	for i, c := range containers {
		fmt.Printf("Container %d: %+v\n", i+1, c)
	}

}

func CompareCarrier(pkg Package, carriers []Carrier) []Quote {
	quotes := []Quote{}
	for _, carrier := range carriers {
		if pkg.WeightKg <= carrier.MaxWeightKg && pkg.WeightKg > 0 {
			priceQuote := CalculatePrice(pkg, carrier)
			quotes = append(quotes, priceQuote)
		}
	}
	return quotes
}

func FindCheapestQuote(quotes []Quote) (Quote, error) {

	if len(quotes) == 0 {
		return Quote{}, errors.New("Empty Quotes")
	}

	cheapest := quotes[0]

	for _, quote := range quotes {
		if quote.TotalPrice < cheapest.TotalPrice {
			cheapest = quote
		}
	}

	return cheapest, nil
}

func CalculatePrice(pkg Package, carrier Carrier) Quote {
	totalPrice := pkg.WeightKg*carrier.PricePerKg + carrier.BasePrice

	quote := Quote{CarrierName: carrier.Name, TotalPrice: totalPrice}

	return quote
}
