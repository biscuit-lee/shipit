package main

import (
	"strings"
	"testing"
)

func TestConfiguredCarrierURLs(t *testing.T) {
	t.Setenv("DHL_BASE_URL", "http://dhl:8081/")
	t.Setenv("POSTNORD_BASE_URL", "https://postnord")
	t.Setenv("UPS_BASE_URL", "http://ups:8083")
	carriers, err := configuredCarriers()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"DHL":      "http://dhl:8081/quote",
		"PostNord": "https://postnord/quote",
		"UPS":      "http://ups:8083/quote",
	}
	for _, c := range carriers {
		if c.URL != want[c.CarrierName] {
			t.Errorf("%s URL = %q, want %q", c.CarrierName, c.URL, want[c.CarrierName])
		}
		delete(want, c.CarrierName)
	}
	if len(want) != 0 {
		t.Errorf("missing carriers: %v", want)
	}
}

func TestInvalidCarrierURL(t *testing.T) {
	for _, raw := range []string{"", "dhl:8081", "ftp://dhl", "http://", "http://:8081", "http://dhl/quote", "http://user:pass@dhl", "http://dhl?x=y", "http://dhl#fragment", "http://dhl:70000"} {
		t.Setenv("DHL_BASE_URL", raw)
		if _, err := configuredCarriers(); err == nil || !strings.Contains(err.Error(), "DHL_BASE_URL") {
			t.Errorf("expected a DHL_BASE_URL error for %q, got %v", raw, err)
		}
	}
}
