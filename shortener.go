package main

import (
	"crypto/rand"
	"errors"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"regexp"
	"sync"
)

// URLShortener бизнес-логика для сокращения URL
type URLShortener struct {
	mapExt2Int map[string]string // map[originalURL]shortID
	mapInt2Ext map[string]string // map[shortID]originalURL
	mu         sync.RWMutex
}

func NewURLShortenerEx() *URLShortener {
	return &URLShortener{
		mapExt2Int: make(map[string]string),
		mapInt2Ext: make(map[string]string),
	}
}

func (us *URLShortener) LogLst() (string, error) {
	log.Printf("------ us mapInt2Ext list ----- ")
	var i int = 0
	for key, url := range us.mapInt2Ext {
		log.Printf("%v) %s\t%s\n", i, key, url)
		i = i + 1
	}
	log.Printf("------------------------------ ")
	return "", nil
}

func (us *URLShortener) Lst(w http.ResponseWriter) (string, error) {
	log.Printf("us mapInt2Ext list")
	for key, url := range us.mapInt2Ext {
		log.Printf("%s\t%s\n", key, url)
		_, err := fmt.Fprintf(w, "%s\t%s\n", key, url)
		if err != nil {
			break
		}
	}
	return "", nil
}

// Shorten создает внутренний идентификатор для URL, сохраняет в map
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("Shorten: invalid URL format: %s", originalURL)
	}

	us.mu.RLock()
	if existing, ok := us.mapExt2Int[originalURL]; ok {
		us.mu.RUnlock()
		return existing, nil
	}
	us.mu.RUnlock()

	shortID, err := generateShortID()
	if err != nil {
		return "", err
	}

	us.mu.Lock()
	us.mapExt2Int[originalURL] = shortID
	us.mapInt2Ext[shortID] = originalURL
	us.mu.Unlock()

	return shortID, nil
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {

	us.mu.RLock()
	defer us.mu.RUnlock()
	if url, ok := us.mapInt2Ext[shortID]; ok {

		return url, nil
	}

	return "", errors.New("not found")
}

// generateShortID генерирует случайный короткий идентификатор
func generateShortID() (string, error) {
	bytes := make([]byte, 16) // 9 байт -> 12 символов base64
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	//uuidStr := base64.RawURLEncoding.EncodeToString(bytes)
	uuidStr := fmt.Sprintf("%x", bytes)
	return uuidStr, nil
}

// isValidURL проверяет корректность URL
func isValidURL(str string) bool {
	re := regexp.MustCompile(`^https?://[^\s/$.?#].[^\s]*$`)
	u, err := url.ParseRequestURI(str)
	if err != nil {
		return false
	}
	return re.MatchString(u.String())
}
