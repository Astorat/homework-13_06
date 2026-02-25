package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandleShorten(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		body           string
		wantStatusCode int
		wantErr        bool
	}{
		{
			name:           "успешное сокращение",
			method:         http.MethodPost,
			body:           `{"url": "https://example.com/long/path"}`,
			wantStatusCode: http.StatusCreated,
			wantErr:        false,
		},
		{
			name:           "невалидный JSON",
			method:         http.MethodPost,
			body:           `{invalid}`,
			wantStatusCode: http.StatusBadRequest,
			wantErr:        true,
		},
		{
			name:           "невалидный URL",
			method:         http.MethodPost,
			body:           `{"url": "not-a-url"}`,
			wantStatusCode: http.StatusBadRequest,
			wantErr:        true,
		},
		{
			name:           "пустой URL",
			method:         http.MethodPost,
			body:           `{"url": ""}`,
			wantStatusCode: http.StatusBadRequest,
			wantErr:        true,
		},
		{
			name:           "неправильный метод GET",
			method:         http.MethodGet,
			body:           "",
			wantStatusCode: http.StatusMethodNotAllowed,
			wantErr:        true,
		},
		{
			name:           "неправильный метод PUT",
			method:         http.MethodPut,
			body:           `{"url": "https://example.com"}`,
			wantStatusCode: http.StatusMethodNotAllowed,
			wantErr:        true,
		},
	}

	shortener := NewURLShortener()
	handler := HandleShorten(shortener)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var req *http.Request
			if tt.body != "" {
				req = httptest.NewRequest(tt.method, "/shorten", bytes.NewBufferString(tt.body))
			} else {
				req = httptest.NewRequest(tt.method, "/shorten", nil)
			}
			req.Header.Set("Content-Type", "application/json")

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatusCode {
				t.Errorf("код ответа = %d, ожидали = %d", rr.Code, tt.wantStatusCode)
			}

			if !tt.wantErr {
				var resp ShortenResponse
				if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
					t.Fatalf("не удалось декодировать ответ: %v", err)
				}
				if resp.ShortURL == "" {
					t.Error("short_url не должен быть пустым")
				}
				if resp.OriginalURL == "" {
					t.Error("original_url не должен быть пустым")
				}
			}

			if tt.wantErr {
				var resp ErrorResponse
				if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
					t.Fatalf("не удалось декодировать ответ ошибки: %v", err)
				}
				if resp.Error == "" {
					t.Error("сообщение об ошибке не должно быть пустым")
				}
			}
		})
	}
}

func TestHandleShorten_ResponseFormat(t *testing.T) {
	shortener := NewURLShortener()
	handler := HandleShorten(shortener)

	body := `{"url": "https://example.com/test"}`
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, ожидали application/json", contentType)
	}

	var resp ShortenResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось декодировать ответ: %v", err)
	}

	if resp.OriginalURL != "https://example.com/test" {
		t.Errorf("original_url = %q, ожидали %q", resp.OriginalURL, "https://example.com/test")
	}

	if len(resp.ShortURL) < 6 {
		t.Errorf("short_url слишком короткий: %q", resp.ShortURL)
	}
}

func TestHandleRedirect(t *testing.T) {
	shortener := NewURLShortener()
	originalURL := "https://example.com/destination"
	shortID, err := shortener.Shorten(originalURL)
	if err != nil {
		t.Fatalf("не удалось сократить URL: %v", err)
	}

	tests := []struct {
		name           string
		path           string
		wantStatusCode int
		wantLocation   string
	}{
		{
			name:           "успешный редирект",
			path:           "/" + shortID,
			wantStatusCode: http.StatusFound,
			wantLocation:   originalURL,
		},
		{
			name:           "несуществующий короткий URL",
			path:           "/nonexistent",
			wantStatusCode: http.StatusNotFound,
			wantLocation:   "",
		},
		{
			name:           "пустой путь",
			path:           "/",
			wantStatusCode: http.StatusBadRequest,
			wantLocation:   "",
		},
	}

	handler := HandleRedirect(shortener)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tt.path, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if rr.Code != tt.wantStatusCode {
				t.Errorf("код ответа = %d, ожидали = %d", rr.Code, tt.wantStatusCode)
			}

			if tt.wantLocation != "" {
				location := rr.Header().Get("Location")
				if location != tt.wantLocation {
					t.Errorf("Location = %q, ожидали = %q", location, tt.wantLocation)
				}
			}
		})
	}
}

func TestHandleRedirect_NotFoundContentType(t *testing.T) {
	shortener := NewURLShortener()
	handler := HandleRedirect(shortener)

	req := httptest.NewRequest(http.MethodGet, "/unknown123", nil)
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	contentType := rr.Header().Get("Content-Type")
	if contentType != "application/json" {
		t.Errorf("Content-Type = %q, ожидали application/json", contentType)
	}

	var resp ErrorResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось декодировать ответ: %v", err)
	}
	if resp.Error == "" {
		t.Error("сообщение об ошибке не должно быть пустым")
	}
}

func TestIntegration_ShortenThenRedirect(t *testing.T) {
	shortener := NewURLShortener()
	shortenHandler := HandleShorten(shortener)
	redirectHandler := HandleRedirect(shortener)

	body := `{"url": "https://example.com/integration-test"}`
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rr := httptest.NewRecorder()
	shortenHandler.ServeHTTP(rr, req)

	if rr.Code != http.StatusCreated {
		t.Fatalf("POST /shorten: код = %d, ожидали %d", rr.Code, http.StatusCreated)
	}

	var resp ShortenResponse
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("не удалось декодировать ответ: %v", err)
	}

	req = httptest.NewRequest(http.MethodGet, "/"+resp.ShortURL, nil)
	rr = httptest.NewRecorder()
	redirectHandler.ServeHTTP(rr, req)

	if rr.Code != http.StatusFound {
		t.Errorf("GET /%s: код = %d, ожидали %d", resp.ShortURL, rr.Code, http.StatusFound)
	}

	location := rr.Header().Get("Location")
	if location != "https://example.com/integration-test" {
		t.Errorf("Location = %q, ожидали %q", location, "https://example.com/integration-test")
	}
}
