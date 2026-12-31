package analysis

import (
	"encoding/json"
	"errors"
	"mime"

	"github.com/aartuur/Vulntrace/internal/transport"
)

func Analyze(res transport.ServerResponse) (ResponseSummary, error) {
	statusCategory := classifyStatusCode(res)
	bodySize := len(res.Body)
	mediaType, _, err := mime.ParseMediaType(res.Headers.Get("Content-Type"))
	isJson := json.Valid(res.Body)

	if err != nil {
		return ResponseSummary{}, errors.New("Errore durante il parsing del media type")
	}
	summary := ResponseSummary{
		StatusCode:     res.StatusCode,
		StatusCategory: statusCategory,
		BodySize:       bodySize,
		ContentType:    mediaType,
		Duration:       res.Duration,
		HeaderCount:    len(res.Headers),
		isJson:         isJson,
	}

	return summary, nil
}
