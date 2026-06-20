package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestShortenHandler(t *testing.T) {
	testsShortenPOST := []struct {
		name       string // Название теста
		method     string // HTTP метод
		body       string // RAW JSON тело запроса
		wantStatus int    // Ожидаемый HTTP статус
		wantErr    bool
	}{
		{
			name:       "пустой GET",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
		{
			name:       "пустой JSON",
			method:     http.MethodPost,
			body:       `{"url": `,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "кривой JSON",
			method:     http.MethodPost,
			body:       `{"ura": "htp://yahoo"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "пустой URL",
			method:     http.MethodPost,
			body:       `{"url": ""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "URL not correct",
			method:     http.MethodPost,
			body:       `{"url": "htp://1313"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "Ok",
			method:     http.MethodPost,
			body:       `{"url": "https://example.com"}`,
			wantStatus: http.StatusOK,
		},
	}

	UrlsMap := NewURLShortener()
	handler := shortenHandler(UrlsMap)

	for _, tt := range testsShortenPOST {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(tt.method, "/shorten", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.ContentLength = int64(len(tt.body))

			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.wantStatus {
				t.Errorf("Status: (%s) recieved: %d, expected: %d (Body: %s)", tt.name, status, tt.wantStatus, rr.Body.String())
			}
		})
	}
}

func TestRedirectHandler(t *testing.T) {
	tests := []struct {
		name           string
		method         string
		path           string
		wantStatus     int
		originURL      string // Оригинальный URL
		wantBodyPrefix string // Ожидаемый текст ошибки
	}{
		{
			name:   "неверный метод - POST",
			method: http.MethodPost,
			path:   "/u",

			wantStatus:     http.StatusMethodNotAllowed,
			wantBodyPrefix: "Method is not Get!\n",
		},
		{
			name:   "пустой url",
			method: http.MethodGet,
			path:   "/",

			wantStatus:     http.StatusNotFound,
			wantBodyPrefix: "404 page not found",
		},
		{
			name:   "/shorten",
			method: http.MethodGet,
			path:   "/shorten",

			wantStatus:     http.StatusNotFound,
			wantBodyPrefix: "404 page not found",
			originURL:      "",
		},
		{
			name:   "incorrect shortID (too short)",
			method: http.MethodGet,
			path:   "/888",

			wantStatus:     http.StatusBadRequest,
			wantBodyPrefix: "short_url is not 6...8 symbols",
			originURL:      "",
		},
		{
			name:   "incorrect shortID (too long)",
			method: http.MethodGet,
			path:   "/888999111222",

			wantStatus:     http.StatusBadRequest,
			wantBodyPrefix: "short_url is not 6...8 symbols",
			originURL:      "",
		},
		{
			name:   "wrong shortID",
			method: http.MethodGet,
			path:   "/aaaa1111",

			wantStatus:     http.StatusNotFound,
			wantBodyPrefix: "Original by short_url not found",
			originURL:      "",
		},
		{
			name:       "Ok",
			method:     http.MethodGet,
			path:       "", // Заполним в цикле
			wantStatus: http.StatusFound,
			originURL:  "https://example.com",
		},
	}

	UrlsMap := NewURLShortener()
	handler := redirectHandler(UrlsMap)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var testShortID string

			if tt.originURL != "" {
				var err error = nil
				testShortID, err = UrlsMap.Shorten(tt.originURL)
				if err != nil {
					t.Fatalf("Shorten.Error shortID creation: %v", err)
				}
				tt.path = "/" + testShortID
			}

			req := httptest.NewRequest(tt.method, tt.path, nil)
			rr := httptest.NewRecorder()
			handler.ServeHTTP(rr, req)

			if status := rr.Code; status != tt.wantStatus {
				t.Errorf("expected status %d, recieved %d\n  Body:\n%s",
					tt.wantStatus, status, rr.Body.String())
			}

			if tt.wantStatus == http.StatusFound {
				location := rr.Header().Get("Location")
				if location != tt.originURL {
					t.Errorf("Origin URL %q <> %q", tt.originURL, location)
				}
			}

			if tt.wantBodyPrefix != "" {
				body := rr.Body.String()
				if !strings.Contains(body, tt.wantBodyPrefix) {
					t.Errorf("expected body %q, recieved:\n %q", tt.wantBodyPrefix, body)
				}
			}
		})
	}
}
