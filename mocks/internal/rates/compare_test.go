package rates

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"shipit/internal/comparison"
)

func TestComparison(t *testing.T) {
	for _, tt := range []struct {
		name               string
		base, rate         int64
		body               string
		status             int
		baseline, combined int64
	}{
		{"DHL", 4000, 1200, `{"baseline":[{"weightGrams":6000},{"weightGrams":4000}],"consolidated":[{"weightGrams":10000}]}`, 200, 20000, 16000},
		{"PostNord", 5500, 700, `{"baseline":[{"weightGrams":6000},{"weightGrams":4000}],"consolidated":[{"weightGrams":10000}]}`, 200, 18000, 12500},
		{"UPS", 8500, 300, `{"baseline":[{"weightGrams":6000},{"weightGrams":4000}],"consolidated":[{"weightGrams":10000}]}`, 200, 20000, 11500},
		{"UPS", 8500, 300, `{"baseline":[{"weightGrams":1},{"weightGrams":4}],"consolidated":[{"weightGrams":5}]}`, 200, 17002, 8502},
		{"UPS", 8500, 300, `{"baseline":[{"weightGrams":1}],"consolidated":[{"weightGrams":2}]}`, 400, 0, 0},
		{"UPS", 8500, 300, `{"baseline":[{"weightGrams":2}],"consolidated":[{"weightGrams":1},{"weightGrams":1}]}`, 400, 0, 0},
		{"UPS", 8500, 300, `{}`, 400, 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Compare(tt.name, tt.base, tt.rate, 0).ServeHTTP(w, httptest.NewRequest("POST", "/compare", strings.NewReader(tt.body)))
			if w.Code != tt.status {
				t.Fatalf("status %d, want %d", w.Code, tt.status)
			}
			if tt.status != 200 {
				return
			}
			var got comparison.Response
			want := comparison.Response{Carrier: tt.name, Simulated: true, Currency: "SEK", Baseline: tt.baseline, Consolidated: tt.combined}
			if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil || got != want {
				t.Errorf("got %+v (%v), want %+v", got, err, want)
			}
		})
	}
}
