package transport_test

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
	client := transport.NewClient(10*time.Second, 1024*1024)

	server := createTestServer(t, func(writer http.ResponseWriter, r *http.Request) {
		writer.Header().Set("Authorization", "Bearer afaboi")
		writer.WriteHeader(http.StatusOK)
		writer.Write([]byte("Richiesta /GET ricevuta"))
	})

	request := transport.Request{
		URL: server.URL, // in questo caso non servono header o body, è una get. Il metodo è gia sottinteso nella funzione
	}
	ctx := context.Background()

	res, err := client.Get(ctx, &request)
	if err != nil {
		t.Fatal("Errore di contesto: %w", err)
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
	client := transport.NewClient(10*time.Second, 1024*1024)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(404)
		w.Write([]byte("404 Not Found"))
	})

	request := transport.Request{
		URL: server.URL,
	}

	ctx := context.Background()

	res, err := client.Get(ctx, &request)
	if err != nil {
		t.Fatal("Errore di contesto: %w", err)
	}

	if res.StatusCode != http.StatusNotFound {
		t.Errorf("[-] Codice ricevuto diverso da 404")
	}
}

func TestGetTimeout(t *testing.T) {
	client := transport.NewClient(100*time.Millisecond, 1024*1024)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(200 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	request := transport.Request{
		URL: server.URL,
	}

	ctx := context.Background()

	_, err := client.Get(ctx, &request)

	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("Expected timeout, got: %v", err)
	}
}

func TestContextTimeout(t *testing.T) {
	client := transport.NewClient(10*time.Second, 1024*1024)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithTimeout(
		context.Background(),
		100*time.Millisecond,
	)
	defer cancel()

	req := transport.Request{
		URL: server.URL,
	}

	_, err := client.Do(ctx, &req)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal("Mi aspettavo un timeout, non ricevuto")
	}
	if !errors.Is(ctx.Err(), context.DeadlineExceeded) {
		t.Fatal("Doveva andare in timeout il context, non è successo")
	}

}

func TestContextCancelation(t *testing.T) {
	client := transport.NewClient(10*time.Second, 1024*1024)

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(500 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	})

	ctx, cancel := context.WithCancel(context.Background())

	request := transport.Request{
		URL: server.URL,
	}

	cancel()
	_, err := client.Do(ctx, &request)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf("L'errore doveva essere un context canceled, ottenuto: %v", err)
	}

}

func TestLimitLowerThanBody(t *testing.T) {
	client := transport.NewClient(10*time.Second, 1024*1024)
	client.MaxBodySize = 10

	fullBody := "AAAAAAAAAAAAAAAAAAAAAAAAA"

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fullBody))
	})

	ctx := context.Background()

	req := transport.Request{
		URL: server.URL,
	}

	res, err := client.Do(ctx, &req)
	if err != nil {
		t.Fatalf("Errore durante l'invio della richiesta: %v", err)
	}
	if string(res.Body) == fullBody {
		t.Fatal("Il body dovrebbe essere più corto del fullbody")
	}

}

func TestLimitEqualToBody(t *testing.T) {
	client := transport.NewClient(10*time.Second, 1024*1024)
	client.MaxBodySize = 10

	fullBody := "AAAAAAAAAA"

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fullBody))
	})

	ctx := context.Background()

	req := transport.Request{
		URL: server.URL,
	}

	res, err := client.Do(ctx, &req)
	if err != nil {
		t.Fatalf("Errore durante l'invio della richiesta: %v", err)
	}
	if string(res.Body) != fullBody {
		t.Fatal("Il body dovrebbe essere uguale al fullbody")
	}
}

func TestLimitHigherThanBody(t *testing.T) {
	client := transport.NewClient(10*time.Second, 1024*1024)
	client.MaxBodySize = 10

	fullBody := "AAAAA"

	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(fullBody))
	})

	ctx := context.Background()

	req := transport.Request{
		URL: server.URL,
	}

	_, err := client.Do(ctx, &req)
	if err != nil {
		t.Fatalf("Non ci dovrebbe essere stato alcun errore, ottenuto: %v", err)
	}
}
