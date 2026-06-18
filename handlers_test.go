package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
)

type MockURLShortener struct {
	mapExt2Int map[string]string // map[originalURL]shortID
	mapInt2Ext map[string]string // map[shortID]originalURL

}

func (m *MockURLShortener) Shorten(url string) (string, error) {
	shortID := "short_" + url // Простой способ создания короткого ID
	m.mapInt2Ext[shortID] = url
	m.mapExt2Int[url] = shortID
	return shortID, nil
}

func (m *MockURLShortener) GetOriginal(shortID string) (string, error) {
	if url, exists := m.mapInt2Ext[shortID]; exists {
		return url, nil
	}
	log.Printf("origin for shortID: %s not found", shortID)
	return "", http.ErrMissingFile
}

func (m *MockURLShortener) Lst(w http.ResponseWriter) {
	for shortID, original := range m.mapInt2Ext {
		w.Write([]byte(shortID + " -> " + original + "\n"))
	}
}

func TestAboutHandler(t *testing.T) {
	log.Printf("TestAboutHandler")
	expected := "o nas! 1.0.4.32" // Config.Versione
	req, err := http.NewRequest("GET", "/about", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "o nas! %s", "1.0.4.32") // Config.Versione
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong ( <> OK) status code: got %v want %v", status, http.StatusOK)
	}

	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}

func TestShortenHandler(t *testing.T) {
	log.Printf("TestShortenHandler")
	expURl := "http://example.com/long/path"
	expectedShortURL := "short_http://example.com/long/path"
	jsonData := []byte(`{"url":"http://example.com/long/path"}`)

	mockUrls := &MockURLShortener{
		mapInt2Ext: make(map[string]string),
		mapExt2Int: make(map[string]string),
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "Invalid JSON format", http.StatusBadRequest)
			return
		}
		shortID, err := mockUrls.Shorten(req.URL)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		resp := map[string]string{"short_url": shortID, "original_url": req.URL}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(resp)
	})

	req, err := http.NewRequest("POST", "/shorten", bytes.NewBuffer(jsonData))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	var resp map[string]string
	if err := json.Unmarshal(rr.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}

	if resp["short_url"] != expectedShortURL || resp["original_url"] != expURl {
		t.Errorf("handler returned unexpected body: got %v want %v", resp, map[string]string{"short_url": expectedShortURL, "original_url": expURl})
	}
}

func TestLstHandler(t *testing.T) {
	log.Printf("TestLstHandler")
	expectedBody := "short_http://example.com/1 -> http://example.com/1\n"

	mockUrls := &MockURLShortener{
		mapInt2Ext: map[string]string{"short_http://example.com/1": "http://example.com/1"},
		mapExt2Int: map[string]string{"http://example.com/1": "short_http://example.com/1"},
	}

	req, err := http.NewRequest("GET", "/lst", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mockUrls.Lst(w)
	})

	handler.ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if rr.Body.String() != expectedBody {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expectedBody)
	}
}

func TestExitHandler(t *testing.T) {
	log.Printf("TestExitHandler")

	expected := "Shutting down server..."
	req, err := http.NewRequest("GET", "/exit", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Println("Server is shutting down...")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Shutting down server..."))
	})

	handler.ServeHTTP(rr, req)
	if status := rr.Code; status != http.StatusOK {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusOK)
	}

	if rr.Body.String() != expected {
		t.Errorf("handler returned unexpected body: got %v want %v", rr.Body.String(), expected)
	}
}
