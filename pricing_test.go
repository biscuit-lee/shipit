package main

import "testing"

func TestCalculatePrice(t *testing.T) {

	tests := []struct {
		name   string
		weight float64
		expect float64
	}{
		{name: "normal package", weight: 5, expect: 15},
		{name: "light package", weight: 1, expect: 7},
		{name: "max weight package", weight: 10, expect: 25},
	}

	carrier := Carrier{
		Name:        "DHL",
		BasePrice:   5,
		PricePerKg:  2,
		MaxWeightKg: 10,
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			pkg := Package{WeightKg: tt.weight}

			quote := CalculatePrice(pkg, carrier)

			if quote.TotalPrice != tt.expect {
				t.Errorf("expected price %v, got %v",
					tt.expect, quote.TotalPrice)
			}
		})
	}
}

func TestFindCheapestQuote(t *testing.T) {
	tests := []struct {
		name    string
		quotes  []Quote
		expect  Quote
		wantErr bool
	}{
		{
			name: "multiple quotes",
			quotes: []Quote{
				{CarrierName: "DHL", TotalPrice: 17},
				{CarrierName: "PostNord", TotalPrice: 16},
				{CarrierName: "Amzn", TotalPrice: 21},
			},
			expect: Quote{
				CarrierName: "PostNord",
				TotalPrice:  16,
			},
			wantErr: false,
		},
		{
			name:    "empty quotes",
			quotes:  []Quote{},
			expect:  Quote{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			quote, err := FindCheapestQuote(tt.quotes)

			if (err != nil) != tt.wantErr {
				t.Errorf("expected error: %v, got: %v", tt.wantErr, err)
			}

			if quote != tt.expect {
				t.Errorf("expected quote: %v, got: %v", tt.expect, quote)
			}
		})
	}

}
