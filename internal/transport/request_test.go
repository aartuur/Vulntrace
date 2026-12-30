package transport

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRequestBuilder(t *testing.T) {
	req := Request{
		Method: "POST",
		URL:    "http://example.com",
		Headers: http.Header{
			"Content-Type": {"application/json"},
		},
		Body: strings.NewReader("{\"user\":\"afaboi\",\"pwd\":\"afaboi\"}"),
	}

	buildedReq, err := req.Build()
	if err != nil {
		t.Fatalf("Errore durante la costruzione della richiesta: %v", err)
	}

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
	buildedReq.Body.Close()
}

func TestBuilderWithClient(t *testing.T) {
	client := NewClient(10 * time.Second)
	req := Request{
		Method:  http.MethodGet,
		URL:     "http://localhost:8000/index.html",
		Headers: nil,
		Body:    nil,
	}

	buildedReq, err := req.Build()
	if err != nil {
		t.Fatalf("Errore durante la costruzione della richiesta: %v", err)
	}
	res, err := client.httpClient.Do(buildedReq)
	if err != nil {
		t.Fatalf("Errore durante l'invio della richiesta: %v", err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("Errore durante la lettura del body: %v", err)
	}
	if string(body) != "Ciao\n" {
		t.Errorf("Il body è stato modificato durante la costruzione, mi aspettavo: %q | ottenuto: %q", "Ciao", body)
	}
	res.Body.Close()

}
