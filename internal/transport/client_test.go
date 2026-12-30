package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func createTestServer(handler http.HandlerFunc) *httptest.Server {
	return httptest.NewServer(handler)
}

func TestGetSuccess(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := createTestServer(func(writer http.ResponseWriter, r *http.Request) {
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte("Richiesta /GET ricevuta"))
	})
	defer server.Close()

	res, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("[-] Request failed: %v", err)
	}

	if res.StatusCode != 200 {
		t.Errorf("[-] Codice ricevuto (%d) non valido", res.StatusCode)
	}
}

func TestGetNotFound(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := createTestServer(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte("404 Not Found"))
	})

	res, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("[-] Request failed: %v", err)
	}

	if res.StatusCode != 404 {
		t.Errorf("[-] Codice ricevuto diverso da 404")
	}
}

func TestGetTimeout(t *testing.T) {
	client := NewClient(10 * time.Second)

	server := createTestServer(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(12 * time.Second)
		w.WriteHeader(http.StatusOK)
	})

	_, err := client.Get(server.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected timeout, got: %v", err)
	}
}
