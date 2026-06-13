package main

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"log"
	"net/http"
	"sync"
)

// Url is one shortened entry.
type Url struct {
	ShortURL    string `json:"shortUrl"`
	OriginalURL string `json:"originalUrl"`
}

// store is our in-memory key/value DB: short code -> original URL.
// The mutex guards it because each HTTP request runs in its own goroutine,
// so concurrent map access would otherwise be a data race.
var (
	store = make(map[string]string)
	mu    sync.RWMutex
)

const base62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// shorten hashes the URL (FNV-1a, 64-bit) and base62-encodes the hash into a
// short code. Same URL -> same code, so shortening twice is idempotent.
func shorten(url string) string {
	h := fnv.New64a()
	h.Write([]byte(url))
	n := h.Sum64()

	if n == 0 {
		return string(base62[0])
	}
	var code []byte
	for n > 0 {
		code = append(code, base62[n%62])
		n /= 62
	}
	return string(code)
}

// shortenHandler accepts POST {"url": "..."} and returns the stored mapping.
func shortenHandler(w http.ResponseWriter, r *http.Request) {
	// if r.Method != http.MethodPost {
	// 	http.Error(w, "only POST allowed", http.StatusMethodNotAllowed)
	// 	return
	// }

	var body struct {
		URL string `json:"url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil || body.URL == "" {
		http.Error(w, "send JSON body: {\"url\": \"https://...\"}", http.StatusBadRequest)
		return
	}

	code := shorten(body.URL)

	mu.Lock()
	store[code] = body.URL
	mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	fmt.Printf("Store: %v\n", store)
	json.NewEncoder(w).Encode(Url{ShortURL: code, OriginalURL: body.URL})
}

// redirectHandler looks up a short code and 302-redirects to the original URL.
// {code} comes from the route pattern below; r.PathValue reads it.
func redirectHandler(w http.ResponseWriter, r *http.Request) {
	code := r.PathValue("code")

	mu.RLock()
	url, ok := store[code] // comma-ok: ok is false if the key isn't in the map
	mu.RUnlock()

	if !ok {
		http.Error(w, "short code not found", http.StatusNotFound)
		return
	}

	http.Redirect(w, r, url, http.StatusFound) // 302 -> browser follows to the original URL
}

func main() {
	fmt.Println("Starting my first GO server!!")

	http.HandleFunc("POST /shorten", shortenHandler)
	http.HandleFunc("GET /{code}", redirectHandler)

	// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
	// 	fmt.Fprintf(w, "Hello, you've requested: %s\n", r.URL.Path)
	// })

	log.Fatal(http.ListenAndServe(":8080", nil))
}
