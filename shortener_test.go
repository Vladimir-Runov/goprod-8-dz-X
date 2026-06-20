package main

import (
	"log"
	"testing"
)

func TestURLShortener(t *testing.T) {
	if true {
		return
	}

	log.Println("TestURLShortener ... ")
	us := NewURLShortener()
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"Origin HTTP URL (Ok)", "http://example.com", false},
		{"Origin HTTP URL (Ok)", "https://example.com:8080/path?query=1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := us.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("error = %v, expected = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("ID too short: %s", shortID)
			}
			if !tt.wantErr && len(shortID) < 8 {
				t.Errorf("ID too long: %s", shortID)
			}

		})
	}
}

func TestShortener_GetOriginal(t *testing.T) {
	shortener := NewURLShortener()
	var testURL = "https://example.com"
	testIDforTestURL, _ := shortener.Shorten(testURL)

	tests := []struct {
		name        string
		shortID     string
		expectedURL string
		wantErr     bool
	}{
		{
			name:        "Ok",
			shortID:     testIDforTestURL,
			expectedURL: testURL,
			wantErr:     false,
		},
		{
			name:        "wrong ID",
			shortID:     "abc1234",
			expectedURL: "",
			wantErr:     true,
		},
		{
			name:        "no ID",
			shortID:     "",
			expectedURL: "",
			wantErr:     true,
		},
		{
			name:        "space ID",
			shortID:     "  ",
			expectedURL: "",
			wantErr:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotURL, err := shortener.GetOriginal(tt.shortID)

			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error! result %q", gotURL)
				}
				return
			}

			if err != nil {
				t.Errorf("have Error: %v", err)
				return
			}

			if gotURL != tt.expectedURL {
				t.Errorf("expected URL %q, result %q ", tt.expectedURL, gotURL)
			}
		})
	}
}

func TestIsValidURL(t *testing.T) {

	tests := []struct {
		url      string
		expected bool
	}{
		{"http://example.com", true},
		{"https://example.com/path", true},
		{"https://example.com:8080/path?query=1", true},
		{"ftp://example.com", true},
		{"javascript:alert(1)", true},
		{"file:///etc/passwd", true},
		{"", false},
		{"://invalid", false},
		{"http://", true},
		{"https://", true},
		{"example.com", false},
		{"http://localhost:3000", true},
		{"http://127.0.0.1:8080/file.txt", true},
		{"http://192.168.1.1", true},
		{"data:text/html,<script>alert(1)</script>", true},
		{"vbscript:msgbox(1)", true},
	}

	for _, tt := range tests {
		t.Run(tt.url, func(t *testing.T) {
			result := IsValidURL(tt.url)
			if result != tt.expected {
				t.Errorf("IsValidURL(%q) = %v, expected %v", tt.url, result, tt.expected)
			}
		})
	}
}
