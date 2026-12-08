package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"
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
	packages := []Package{
		{WeightKg: 6},
		{WeightKg: 4},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	start := time.Now()

	quotes, err := FetchAllQuotesConcurrent(packages, carriers, ctx)
	if err != nil {
		log.Fatal(err)
	}

	elapsed := time.Since(start)

	fmt.Printf("Quotes: %+v\n", quotes)
	fmt.Printf("Execution time: %v\n", elapsed)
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
