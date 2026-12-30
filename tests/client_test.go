package transport

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/aartuur/Vulntrace/internal/transport"
)

func createTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server
}

func TestGetSuccess(t *testing.T) {
	client := transport.NewClient(10 * time.Second)

	server := createTestServer(t, func(writer http.ResponseWriter, r *http.Request) {
		writer.Header().Set("Authorization", "Bearer afaboi")
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte("Richiesta /GET ricevuta"))
	})

	res, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("[-] Request failed: %v", err)
	}

	if res.StatusCode != http.StatusOK {
		t.Errorf("[-] Codice ricevuto (%d) non valido", res.StatusCode)
	}

	if string(res.Body) != "Richiesta /GET ricevuta" {
		t.Errorf("[-] Ricevuta risposta vuota")
	}

	if res.Headers.Get("Authorization") != "Bearer afaboi" {
		t.Errorf("[-] Errore nella ricezione dell'header di autenticazione")
	}
}

func TestGetNotFound(t *testing.T) {
	client := transport.NewClient(10 * time.Second)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte("404 Not Found"))
	})

	res, err := client.Get(server.URL)
	if err != nil {
		t.Fatalf("[-] Request failed: %v", err)
	}

	if res.StatusCode != http.StatusNotFound {
		t.Errorf("[-] Codice ricevuto diverso da 404")
	}
}

func TestGetTimeout(t *testing.T) {
	client := transport.NewClient(100 * time.Millisecond)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	_, err := client.Get(server.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected timeout, got: %v", err)
	}
}
