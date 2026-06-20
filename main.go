package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
)

func main() {
	UrlsMap := NewURLShortener()

	// 1. POST /shorten — точное совпадение пути для сокращения URL
	http.HandleFunc("/shorten", shortenHandler(UrlsMap))

	// 2. GET /{short_url} — все пути кроме /shorten
	http.HandleFunc("/", redirectHandler(UrlsMap))

	log.Printf("Starting server 'UrlShortener' ver. 1.0.4.32 at :8088")
	log.Fatal(http.ListenAndServe(":8088", nil))
}

// shortenHandler для POST /shorten
// POST /shorten - сокращение URL:
// · принимает JSON: {“url”: “example.com.../long/path”};
// · возвращает JSON: {“short_url”: “abc123”, “original_url”: “example.com.../long/path”};
// · генерирует уникальный короткий идентификатор (6-8 символов).
func shortenHandler(UrlsMap *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		var req struct {
			URL string `json:"url"`
		}

		defer r.Body.Close()

		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			//http.Error(w, fmt.Printf("Invalid JSON format:{%s}, Example: {“url”: “example.com.../long/path”}", r.Body), http.StatusBadRequest)
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}
		if req.URL == "" {
			http.Error(w, "no URL", http.StatusBadRequest)
			return
		}

		shortID, err := UrlsMap.Shorten(req.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		log.Printf("shorten URL (short ID = %s) -> %s", shortID, req.URL)
		resp := map[string]string{"short_url": shortID, "original_url": req.URL}
		if err := json.NewEncoder(w).Encode(resp); err != nil {
			http.Error(w, err.Error(), http.DefaultMaxHeaderBytes)
		}
	}
}

// GET /{short_url} - получение оригинального URL:
// · принимает короткий идентификатор в пути;
// · возвращает HTTP 302 редирект на оригинальный URL;
// · при отсутствии URL возвращает 404.
func redirectHandler(UrlsMap *URLShortener) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method is not Get!", http.StatusMethodNotAllowed)
			return
		}

		shortID := strings.TrimPrefix(r.URL.Path, "/")
		if shortID == "" || shortID == "shorten" {
			http.NotFound(w, r)
			return
		}

		if shortID == "" {
			http.NotFound(w, r)
			return
		}

		lenId := len(shortID)
		if lenId < 6 || lenId > 8 { // shortID не соответствует длине 6-8 символов,
			http.Error(w, "short_url is not 6...8 symbols", http.StatusBadRequest)
			return
		}

		originalURL, err := UrlsMap.GetOriginal(shortID)
		if err != nil { // при отсутствии URL возвращает 404.
			http.Error(w, "Original by short_url not found", http.StatusNotFound)
			return
		}
		log.Printf("redirect (short ID = %s) <- %s", shortID, originalURL)
		http.Redirect(w, r, originalURL, http.StatusFound) //  HTTP 302 редирект на оригинальный URL;
	}
}
