package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

type Config struct {
	Port       string
	ServerName string
	Versione   string
}

// go run ./main.go
func main() {

	config := Config{
		Port:       ":8088",
		ServerName: "UrlShortener",
		Versione:   "1.0.4.32",
	}

	UrlsMap := NewURLShortenerEx()

	http.HandleFunc("/exit", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Server is shutting down...")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Shutting down server...")) // Send response before exiting
		os.Exit(0)
	})
	http.HandleFunc("/lst", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		UrlsMap.Lst(w)
	})

	http.HandleFunc("/about", func(w http.ResponseWriter, r *http.Request) {
		log.Println("about")
		fmt.Fprintf(w, "o nas! %s", config.Versione)
	})

	http.HandleFunc("/shorten", func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			//http.Error(w, fmt.Printf("Invalid JSON format:{%s}, Example: {“url”: “example.com.../long/path”}", r.Body), http.StatusBadRequest)
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}
		shortID, err := UrlsMap.Shorten(req.URL)
		log.Printf("shortID %s", shortID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp := map[string]string{"short_url": shortID, "original_url": req.URL}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	})

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { //  GET /{short_url} - получение оригинального URL
		log.Println("short...")
		shortID := strings.TrimPrefix(r.URL.Path, "/")
		if shortID == "" {
			log.Println("short...1")
			http.NotFound(w, r)
			return
		}
		log.Printf("shortID = %s", shortID)
		originalURL, err := UrlsMap.GetOriginal(shortID)
		if err != nil { // при отсутствии URL возвращает 404.
			http.Error(w, "URL not found", http.StatusNotFound)
			return
		}
		log.Printf("shortID = %s->%s", shortID, originalURL)
		http.Redirect(w, r, originalURL, http.StatusFound) //  возвращает HTTP 302 редирект на оригинальный URL;
	})

	log.Printf("Starting server '%s' ver.%s at: %s", config.ServerName, config.Versione, config.Port)

	server := &http.Server{Addr: config.Port}

	go func() {
		log.Printf("[%s] Server listening on %s", config.ServerName, config.ServerName)
		if err := server.ListenAndServe(); err != nil {
			log.Fatal(err)
		}
	}()

	sigs := make(chan os.Signal, 1)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM)

	<-sigs // Wait for a termination signal
	log.Printf("[%s] Shutting down server...", config.ServerName)
	if err := server.Close(); err != nil {
		log.Fatal(err) // Handle error during server shutdown
	}
}
