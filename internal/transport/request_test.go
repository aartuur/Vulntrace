package transport_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/aartuur/Vulntrace/internal/transport"
)

func TestRequestBuilder(t *testing.T) {
	req := transport.Request{
		Method: "POST",
		URL:    "http://example.com",
		Headers: http.Header{
			"Content-Type": {"application/json"},
		},
		Body: strings.NewReader("{\"user\":\"afaboi\",\"pwd\":\"afaboi\"}"),
	}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	buildedReq, err := req.Build(ctx)
	if err != nil {
		t.Fatalf("Errore durante la costruzione della richiesta: %v", err)
	}
	defer cancel()

	if buildedReq.Method != http.MethodPost {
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
	if string(body) != "{\"user\":\"afaboi\",\"pwd\":\"afaboi\"}" {
		t.Errorf("[-] Il body è cambiato durante la costruzione, ottenuto %v", string(body))
	}
	defer buildedReq.Body.Close()
}

func TestBuilderWithClient(t *testing.T) {
	server := createTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		w.Write([]byte("{\"user\":\"afaboi\"}"))
	})
	client := transport.NewClient(10*time.Second, 1024*1024)
	req := transport.Request{
		Method:  http.MethodGet,
		URL:     server.URL,
		Headers: nil,
		Body:    nil,
	}
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)

	res, err := client.Do(ctx, &req)
	if err != nil {
		t.Fatalf("Errore durante l'invio della richiesta: %v", err)
	}
	defer cancel()
	if string(res.Body) != "{\"user\":\"afaboi\"}" {
		t.Errorf("Il body è stato modificato durante la costruzione")
	}
}
