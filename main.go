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
	WeightKg float64 `json:"weightKg"`
}

type Quote struct {
	CarrierName string
	TotalPrice  float64
}

func main() {
	fmt.Println("Server running on port 8080")

	err := StartServer()

	if err != nil {
		fmt.Println(err)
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
