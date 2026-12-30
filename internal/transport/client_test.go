package transport

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func createTestServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)

	return server
}

func TestGetSuccess(t *testing.T) {
	client := NewClient(10 * time.Second)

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
	client := NewClient(10 * time.Second)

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
	client := NewClient(100 * time.Millisecond)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	_, err := client.Get(server.URL)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected timeout, got: %v", err)
	}
}

func TestRequestBuilder(t *testing.T) {
	req := Request{
		Method: "POST",
		URL:    "http://example.com",
		Headers: http.Header{
			"Content-Type": {"application/json"},
		},
		Body: strings.NewReader("{'user':'afaboi','pwd':'afaboi'}"),
	}

	buildedReq, err := req.Build()
	if err != nil {
		t.Fatalf("Errore durante la costruzione della richiesta: %v", err)
	}

	if buildedReq.Method != "POST" {
		t.Errorf("[-] Il metodo dovrebbe essere POST, invece è %s", buildedReq.Method)
	}
	if buildedReq.URL.String() != "http://example.com" {
		t.Errorf("[-] Url diverso da quello specificato durante la costruzione, ottenuto %v", buildedReq.URL.String())
	}
	if buildedReq.Header.Get("Content-Type") != "application/json" {
		t.Errorf("[-] Header Content-Type cambiato durante la costruzione, ottenuto: %v", buildedReq.Header.Get("Content-Type"))
	}

	body, err := io.ReadAll(buildedReq.Body)
	if err != nil {
		t.Fatalf("Errore durante la lettura del body: %v", err)
	}
	if string(body) != "{'user':'afaboi','pwd':'afaboi'}" {
		t.Errorf("[-] Il body è cambiato durante la costruzione, ottenuto %v", string(body))
	}
}
