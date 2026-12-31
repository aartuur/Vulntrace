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

	summary := analysis.Analyze(serverResponse)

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

func TestStatusClassification(t *testing.T) {
	testcases := []struct {
		Name     string
		Input    int
		Expected string
	}{
		{"Informational", 140, "informational"},
		{"Success", 253, "success"},
		{"Redirection", 319, "redirection"},
		{"Client Error", 401, "client-error"},
		{"Server Error", 503, "server-error"},
		{"Not valid", 999, "not-valid"},
	}
	for _, test := range testcases {
		t.Run(test.Name, func(t *testing.T) {
			category := analysis.ClassifyStatusCode(test.Input)
			if category != test.Expected {
				t.Errorf("La categoria calcolata e quella attesa non corrispondono")
			}
		})
	}

}
