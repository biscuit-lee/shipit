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
		{WeightKg: 5},
		{WeightKg: 8},
		{WeightKg: 4},
		{WeightKg: 2},
		{WeightKg: 10},
		{WeightKg: 1},
	}

	conatiners, error := FirstFit(pkgs, 10)

	if error != nil {
		fmt.Println("Error:", error)
		return
	}

	fmt.Println("Containers:")
	for i, c := range conatiners {
		fmt.Printf("Container %d: %v\n", i+1, c)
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
