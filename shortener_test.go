package main

import (
	"log"
	"testing"
)

func TestURLShortener(t *testing.T) {
	log.Println("TestURLShortener ... ")
	us := NewURLShortenerEx()
	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"валидный HTTP URL", "http://example.com", false},
		{"валидный HTTPS URL", "https://google.com/search?q=test", false},
		{"невалидный URL", "not-a-url", true},
		{"невалидный URL", "https://qna-x-xx.habr.com s", true},
		{"пустая строка", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			shortID, err := us.Shorten(tt.url)
			if (err != nil) != tt.wantErr {
				t.Errorf("ошибка = %v, ожидали ошибку = %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && len(shortID) < 6 {
				t.Errorf("ID слишком короткий: %s", shortID)
			}
		})
	}

	us.LogLst()
	log.Println("TestURLShortener exit Ok ")
}
