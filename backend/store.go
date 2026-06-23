package main

import (
	"hash/fnv"
	"sync"
)

const base62 = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"

// Store is our in-memory key/value DB: short code -> original URL.
// The RWMutex guards the map because each HTTP request runs in its own
// goroutine, so concurrent map access would otherwise be a data race.
// Keeping the lock next to the data means callers can't forget to hold it.
type Store struct {
	mu sync.RWMutex
	m  map[string]string
}

// NewStore returns a ready-to-use, empty Store.
func NewStore() *Store {
	return &Store{m: make(map[string]string)}
}

// Save stores code -> url. Safe for concurrent use.
func (s *Store) Save(code, url string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[code] = url
}

// Get returns the original URL for a code. ok is false if the code is unknown.
func (s *Store) Get(code string) (url string, ok bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	url, ok = s.m[code]
	return
}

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
