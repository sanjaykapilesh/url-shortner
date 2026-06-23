package main

import (
	"html/template"
	"log"
	"net/http"
)

// App bundles the dependencies handlers need: the data store and the parsed
// templates. Handlers are methods on App so they share this state without
// reaching for package-level globals.
type App struct {
	store *Store
	tmpl  *template.Template
}

// result is the data passed to the result fragment after a successful shorten.
type result struct {
	Code        string
	OriginalURL string
	ShortURL    string // full short URL (scheme+host+code), for display and copy
}

// indexHandler renders the full page with the form (GET /).
func (a *App) indexHandler(w http.ResponseWriter, r *http.Request) {
	if err := a.tmpl.ExecuteTemplate(w, "index.html", nil); err != nil {
		log.Printf("render index: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// shortenHandler accepts the HTMX form post (POST /shorten), stores the
// mapping, and returns an HTML fragment that HTMX swaps into the page.
// HTMX submits forms as application/x-www-form-urlencoded, so we read
// r.FormValue rather than decoding JSON.
func (a *App) shortenHandler(w http.ResponseWriter, r *http.Request) {
	url := r.FormValue("url")
	if url == "" {
		// Render a styled fragment (200) so HTMX swaps it into #result,
		// rather than replacing the page with raw error text.
		if err := a.tmpl.ExecuteTemplate(w, "error.html", "Please enter a URL to shorten."); err != nil {
			log.Printf("render error: %v", err)
		}
		return
	}

	code := shorten(url)
	a.store.Save(code, url)

	// Build the full short URL incl. scheme so it's copy-paste ready and
	// works behind a TLS-terminating proxy when hosted.
	scheme := "http"
	if r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	shortURL := scheme + "://" + r.Host + "/" + code

	data := result{Code: code, OriginalURL: url, ShortURL: shortURL}
	if err := a.tmpl.ExecuteTemplate(w, "result.html", data); err != nil {
		log.Printf("render result: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
	}
}

// redirectHandler looks up a short code and 302-redirects to the original URL
// (GET /{code}). This is the lowest-specificity route, so it only runs when a
// path didn't match "/" or "/shorten".
func (a *App) redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	url, ok := a.store.Get(code)
	if !ok {
		http.Error(w, "short code not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound) // 302 -> browser follows to the original URL
}
