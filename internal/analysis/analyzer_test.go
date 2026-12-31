package analysis_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/aartuur/Vulntrace/internal/analysis"
	"github.com/aartuur/Vulntrace/internal/transport"
)

func TestAnalyzerBasic(t *testing.T) {
	resBody := []byte("{\"user\":\"afaboi\"}")
	serverResponse := transport.ServerResponse{
		StatusCode: 200,
		Headers: http.Header{
			"Content-Type": {"application/json"},
		},
		Body:          resBody,
		Duration:      250 * time.Millisecond,
		ContentLength: int64(len(resBody)),
	}

	summary, err := analysis.Analyze(serverResponse)
	if err != nil {
		t.Fatalf("Errore durante l'analisi: %v", err)
	}

	if summary.StatusCategory != "success" {
		t.Errorf("Il codice dovrebbe essere di categoria success")
	}
	if summary.HeaderCount != 1 {
		t.Errorf("La dimensione degli header dovrebbe essere 1")
	}
	if summary.BodySize != len(resBody) {
		t.Errorf("La lunghezza del body dovrebbe essere %d", len(resBody))
	}
	if summary.ContentType != "application/json" {
		t.Errorf("Il Content-Type dovrebbe essere application/json")
	}
}
