package main

import (
	"errors"
	"fmt"
	"math/rand"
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

func NewURLShortener() *URLShortener {
	return &URLShortener{
		mapExt2Int: make(map[string]string),
		mapInt2Ext: make(map[string]string),
	}
}

/*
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
}*/

// Shorten создает внутренний идентификатор для URL, сохраняет в map
func (us *URLShortener) Shorten(originalURL string) (string, error) {
	if !isValidURL(originalURL) {
		return "", fmt.Errorf("Invalid URL")
	}

	us.mu.RLock()
	defer us.mu.RUnlock()

	if existing, ok := us.mapExt2Int[originalURL]; ok {
		return existing, nil
	}
	shortID, err := generateShortID()
	if err != nil {
		return "", err
	}
	for {
		if _, exists := us.mapInt2Ext[shortID]; exists {
			shortID, err = generateShortID()
			if err != nil {
				return "", err
			}
		} else {
			us.mapExt2Int[originalURL] = shortID
			us.mapInt2Ext[shortID] = originalURL
			return shortID, nil
		}
	}
	//	return "", fmt.Errorf("Shorten: unexpected error in generating short ID")
}

// GetOriginal возвращает оригинальный URL по короткому ID
func (us *URLShortener) GetOriginal(shortID string) (string, error) {

	us.mu.RLock()
	defer us.mu.RUnlock()
	if url, ok := us.mapInt2Ext[shortID]; ok {

		return url, nil
	}

	return "", errors.New("Origin URL not found")
}

const shortIDLength = 8
const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
const len_charset = len(charset)

// generateShortID генерирует случайный короткий буквернно-цифровой идентификатор длиной 8 символов.
func generateShortID() (string, error) {
	shortID := make([]byte, shortIDLength)
	for i := range shortID {
		shortID[i] = charset[rand.Intn(len_charset)]
	}

	return string(shortID), nil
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

var urlRegex = regexp.MustCompile(`^[a-zA-Z0-9+.-]+:.*$`)

func IsValidURL(rawURL string) bool {
	return urlRegex.MatchString(rawURL)
}
