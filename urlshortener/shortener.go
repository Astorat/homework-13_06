package main

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"sync"
)

var (
	ErrInvalidURL = errors.New("invalid URL: must be a valid HTTP or HTTPS address")
	ErrEmptyURL   = errors.New("URL must not be empty")
	ErrNotFound   = errors.New("short URL not found")
)

type URLShortener struct {
	urls map[string]string
	mu   sync.RWMutex
}

func NewURLShortener() *URLShortener {
	return &URLShortener{
		urls: make(map[string]string),
	}
}

func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if strings.TrimSpace(originalURL) == "" {
		return "", ErrEmptyURL
	}

	if !isValidURL(originalURL) {
		return "", ErrInvalidURL
	}

	shortID := generateShortID()

	us.mu.Lock()
	us.urls[shortID] = originalURL
	us.mu.Unlock()

	return shortID, nil
}

func (us *URLShortener) GetOriginal(shortID string) (string, error) {
	us.mu.RLock()
	defer us.mu.RUnlock()

	originalURL, ok := us.urls[shortID]
	if !ok {
		return "", ErrNotFound
	}

	return originalURL, nil
}

func generateShortID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	encoded := base64.URLEncoding.EncodeToString(b)
	return encoded[:8]
}

func isValidURL(str string) bool {
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
