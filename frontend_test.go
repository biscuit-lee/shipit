package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFrontend(t *testing.T) {
	mux := newMux(nil, 1)
	for _, tt := range []struct {
		path        string
		status      int
		contentType string
	}{
		{"/", 200, "text/html"},
		{"/web/app.js", 200, "text/javascript"},
		{"/web/preview.js", 200, "text/javascript"},
		{"/web/vendor/gsap.min.js", 200, "text/javascript"},
		{"/web/style.css", 200, "text/css"},
		{"/sample.json", 200, "application/json"},
		{"/web/", 404, "text/plain"},
		{"/docs/mvp/examples/result.json", 404, "text/plain"},
		{"/server.go", 404, "text/plain"},
	} {
		t.Run(tt.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tt.path, nil))
			if w.Code != tt.status || !strings.HasPrefix(w.Header().Get("Content-Type"), tt.contentType) {
				t.Errorf("got %d %q, want %d %q", w.Code, w.Header().Get("Content-Type"), tt.status, tt.contentType)
			}
			if tt.path == "/sample.json" {
				sameJSON(t, w.Body.Bytes(), example(t, "shipment"))
			}
		})
	}
}
