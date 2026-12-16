package main

import (
	"errors"
	"log/slog"
	"os"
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
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	slog.Info("starting Shipit", "simulated", true)
	if err := StartServer(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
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
