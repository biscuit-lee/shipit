package main

import (
	"embed"
	"net/http"
)

// Only expose the browser assets and the same sample used by the API tests.
//
//go:embed web/index.html web/*.css web/*.js web/vendor/* docs/mvp/examples/shipment.json
var frontend embed.FS

func registerFrontend(mux *http.ServeMux) {
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, frontend, "web/index.html")
	})
	mux.HandleFunc("GET /sample.json", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, frontend, "docs/mvp/examples/shipment.json")
	})
	mux.HandleFunc("GET /web/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path[len(r.URL.Path)-1] == '/' {
			http.NotFound(w, r)
			return
		}
		http.ServeFileFS(w, r, frontend, r.URL.Path[1:])
	})
}
