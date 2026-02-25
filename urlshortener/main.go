package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

type ShortenRequest struct {
	URL string `json:"url"`
}

type ShortenResponse struct {
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func HandleShorten(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeJSON(w, http.StatusMethodNotAllowed, ErrorResponse{Error: "method not allowed"})
			return
		}

		var req ShortenRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "invalid JSON"})
			return
		}

		shortID, err := shortener.Shorten(req.URL)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
			return
		}

		writeJSON(w, http.StatusCreated, ShortenResponse{
			ShortURL:    shortID,
			OriginalURL: req.URL,
		})
	}
}

func HandleRedirect(shortener *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		shortID := strings.TrimPrefix(r.URL.Path, "/")
		if shortID == "" {
			writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: "short URL is required"})
			return
		}

		originalURL, err := shortener.GetOriginal(shortID)
		if err != nil {
			writeJSON(w, http.StatusNotFound, ErrorResponse{Error: "short URL not found"})
			return
		}

		http.Redirect(w, r, originalURL, http.StatusFound)
	}
}

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func main() {
	shortener := NewURLShortener()

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", HandleShorten(shortener))
	mux.HandleFunc("/", HandleRedirect(shortener))

	addr := ":8080"
	fmt.Printf("Server starting on %s\n", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
