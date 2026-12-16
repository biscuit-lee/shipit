package main

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// A carrier origin serves both /quote and /compare.
func carrierQuoteURL(name, fallback string) (string, error) {
	key := strings.ToUpper(name) + "_BASE_URL"
	raw, ok := os.LookupEnv(key)
	if !ok {
		raw = fallback
	}
	origin, err := url.Parse(raw)
	if err != nil || (origin.Scheme != "http" && origin.Scheme != "https") ||
		origin.Hostname() == "" || origin.User != nil || strings.HasSuffix(origin.Host, ":") ||
		(origin.EscapedPath() != "" && origin.EscapedPath() != "/") || strings.ContainsAny(raw, "?#") {
		return "", fmt.Errorf("%s must be an HTTP(S) origin such as http://dhl:8081", key)
	}
	if port := origin.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return "", fmt.Errorf("%s port must be between 1 and 65535", key)
		}
	}
	origin.Path = "/quote"
	return origin.String(), nil
}
