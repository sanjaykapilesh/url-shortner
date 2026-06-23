package main

import (
	"html/template"
	"log"
	"net/http"
	"os"
)

func main() {
	// Listen address is configurable via PORT so the app works on hosts
	// (Render, Fly, Cloud Run, ...) that inject the port; defaults to :8080.
	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	log.Printf("Starting URL shortener server on %s", addr)

	// Parse all templates once at startup. template.Must panics if any
	// template is malformed, so we fail fast rather than at request time.
	tmpl := template.Must(template.ParseGlob("templates/*.html"))

	app := &App{
		store: NewStore(),
		tmpl:  tmpl,
	}

	mux := http.NewServeMux()
	
	mux.HandleFunc("GET /{$}", app.indexHandler)
	mux.HandleFunc("POST /shorten", app.shortenHandler)

	// Redirect
	mux.HandleFunc("GET /{code}", app.redirectHandler)
	
	// Static
	mux.Handle("GET /styles/", http.StripPrefix("/styles/", http.FileServer(http.Dir("styles"))))

	log.Fatal(http.ListenAndServe(addr, mux))
}
