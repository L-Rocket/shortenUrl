package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

type urlRecord struct {
	ID         string `json:"id"`
	LongURL    string `json:"longUrl"`
	ShortCode  string `json:"shortCode"`
	ShortURL   string `json:"shortUrl"`
	ClickCount int    `json:"clickCount"`
	CreatedAt  string `json:"createdAt"`
}

type store struct {
	mu     sync.RWMutex
	rows   []urlRecord
	byCode map[string]int
}

type createURLRequest struct {
	LongURL string `json:"longUrl"`
}

func main() {
	baseURL := getBaseURL()
	port := getEnv("APP_PORT", "8080")
	s := newStore(baseURL)

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/urls", s.handleURLs)
	mux.HandleFunc("/", s.handleRedirect)

	addr := ":" + port
	log.Printf("mock API listening on %s", addr)
	if err := http.ListenAndServe(addr, withCORS(mux)); err != nil {
		log.Fatal(err)
	}
}

func newStore(baseURL string) *store {
	now := time.Now().UTC()
	seed := []urlRecord{
		{
			ID:         "m-1",
			LongURL:    "https://developer.mozilla.org/en-US/docs/Web/JavaScript",
			ShortCode:  "js101",
			ShortURL:   baseURL + "/js101",
			ClickCount: 12,
			CreatedAt:  now.Add(-2 * time.Hour).Format(time.RFC3339),
		},
		{
			ID:         "m-2",
			LongURL:    "https://go.dev/doc/tutorial/getting-started",
			ShortCode:  "go202",
			ShortURL:   baseURL + "/go202",
			ClickCount: 4,
			CreatedAt:  now.Add(-70 * time.Minute).Format(time.RFC3339),
		},
	}

	idx := make(map[string]int, len(seed))
	for i, row := range seed {
		idx[row.ShortCode] = i
	}

	return &store{
		rows:   seed,
		byCode: idx,
	}
}

func (s *store) handleURLs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.handleListURLs(w)
	case http.MethodPost:
		s.handleCreateURL(w, r)
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	}
}

func (s *store) handleListURLs(w http.ResponseWriter) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	items := make([]urlRecord, len(s.rows))
	copy(items, s.rows)
	writeJSON(w, http.StatusOK, map[string]any{"data": items})
}

func (s *store) handleCreateURL(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req createURLRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json body"})
		return
	}

	longURL := strings.TrimSpace(req.LongURL)
	if !isValidURL(longURL) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid longUrl"})
		return
	}

	code := s.nextCode()
	rec := urlRecord{
		ID:         fmt.Sprintf("m-%d", time.Now().UnixNano()),
		LongURL:    longURL,
		ShortCode:  code,
		ShortURL:   getBaseURL() + "/" + code,
		ClickCount: 0,
		CreatedAt:  time.Now().UTC().Format(time.RFC3339),
	}

	s.mu.Lock()
	s.rows = append([]urlRecord{rec}, s.rows...)
	s.byCode = rebuildIndex(s.rows)
	s.mu.Unlock()

	writeJSON(w, http.StatusCreated, map[string]any{"data": rec})
}

func (s *store) handleRedirect(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/" {
		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		return
	}

	if strings.HasPrefix(r.URL.Path, "/api/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}

	code := strings.TrimPrefix(r.URL.Path, "/")
	if code == "" || strings.Contains(code, "/") {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "short code not found"})
		return
	}

	s.mu.Lock()
	idx, ok := s.byCode[code]
	if !ok {
		s.mu.Unlock()
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "short code not found"})
		return
	}
	rec := s.rows[idx]
	rec.ClickCount++
	s.rows[idx] = rec
	s.mu.Unlock()

	http.Redirect(w, r, rec.LongURL, http.StatusFound)
}

func (s *store) nextCode() string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

	s.mu.RLock()
	defer s.mu.RUnlock()

	for {
		b := make([]byte, 6)
		for i := range b {
			b[i] = chars[rand.Intn(len(chars))]
		}
		code := string(b)
		if _, exists := s.byCode[code]; !exists {
			return code
		}
	}
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Access-Control-Allow-Methods", "GET,POST,OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, code int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}

func isValidURL(raw string) bool {
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}

func getBaseURL() string {
	if v := strings.TrimSpace(os.Getenv("BASE_URL")); v != "" {
		return strings.TrimRight(v, "/")
	}
	port := getEnv("APP_PORT", "8080")
	return "http://localhost:" + port
}

func getEnv(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func rebuildIndex(items []urlRecord) map[string]int {
	m := make(map[string]int, len(items))
	for i, item := range items {
		m[item.ShortCode] = i
	}
	return m
}
