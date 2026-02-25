package main

import (
	"testing"
)

func TestURLShortener_Shorten(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"HTTPS с портом", "https://localhost:3000/path", false},
		{"HTTP с фрагментом", "http://example.com/page#section", false},
		{"невалидный URL без схемы", "not-a-url", true},
		{"пустая строка", "", true},
		{"только пробелы", "   ", true},
		{"FTP схема", "ftp://files.example.com", true},
		{"относительный путь", "/just/a/path", true},
		{"без хоста", "http://", false},
	}

	shortener := NewURLShortener()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := shortener.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("короткий ID слишком короткий: %s", shortID)
			}
		})
	}
}

func TestURLShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()

	originalURL := "https://example.com/very/long/path"
	shortID, err := shortener.Shorten(originalURL)
	if err != nil {
		t.Fatalf("не удалось сократить URL: %v", err)
	}

	tests := []struct {
		name    string
		shortID string
		wantURL string
		wantErr bool
	}{
		{"существующий короткий ID", shortID, originalURL, false},
		{"несуществующий короткий ID", "nonexistent", "", true},
		{"пустой короткий ID", "", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotURL, err := shortener.GetOriginal(tt.shortID)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if gotURL != tt.wantURL {
				t.Errorf("получили URL = %q, ожидали = %q", gotURL, tt.wantURL)
			}
		})
	}
}

func TestURLShortener_Shorten_Uniqueness(t *testing.T) {
	shortener := NewURLShortener()
	seen := make(map[string]bool)
	url := "https://example.com"

	for i := 0; i < 100; i++ {
		shortID, err := shortener.Shorten(url)
		if err != nil {
			t.Fatalf("итерация %d: не удалось сократить URL: %v", i, err)
		}
		if seen[shortID] {
			t.Fatalf("итерация %d: дублирующийся короткий ID: %s", i, shortID)
		}
		seen[shortID] = true
	}
}

func TestURLShortener_RoundTrip(t *testing.T) {
	shortener := NewURLShortener()
	urls := []string{
		"https://example.com",
		"http://test.org/path?q=1&r=2",
		"https://sub.domain.com/a/b/c",
	}

	for _, originalURL := range urls {
		t.Run(originalURL, func(t *testing.T) {
			shortID, err := shortener.Shorten(originalURL)
			if err != nil {
				t.Fatalf("не удалось сократить: %v", err)
			}

			got, err := shortener.GetOriginal(shortID)
			if err != nil {
				t.Fatalf("не удалось получить оригинал: %v", err)
			}

			if got != originalURL {
				t.Errorf("получили = %q, ожидали = %q", got, originalURL)
			}
		})
	}
}

func TestGenerateShortID(t *testing.T) {
	id := generateShortID()
	if len(id) < 6 || len(id) > 8 {
		t.Errorf("длина ID = %d, ожидали 6-8 символов", len(id))
	}
}

func TestGenerateShortID_Uniqueness(t *testing.T) {
	seen := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		id := generateShortID()
		if seen[id] {
			t.Fatalf("дублирующийся ID на итерации %d: %s", i, id)
		}
		seen[id] = true
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name string
		url  string
		want bool
	}{
		{"HTTP URL", "http://example.com", true},
		{"HTTPS URL", "https://example.com", true},
		{"HTTPS с путём", "https://example.com/path/to/page", true},
		{"HTTPS с параметрами", "https://example.com?key=value", true},
		{"FTP", "ftp://example.com", false},
		{"без схемы", "example.com", false},
		{"пустая строка", "", false},
		{"просто текст", "not a url at all", false},
		{"только схема", "http://", true},
		{"javascript URI", "javascript:alert(1)", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isValidURL(tt.url); got != tt.want {
				t.Errorf("isValidURL(%q) = %v, ожидали %v", tt.url, got, tt.want)
			}
		})
	}
}
