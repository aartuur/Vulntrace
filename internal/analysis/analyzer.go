package analysis

import (
	"encoding/json"
	"mime"

	"github.com/aartuur/Vulntrace/internal/transport"
)

func Analyze(res transport.ServerResponse) (ResponseSummary, error) {
	var mediaType string
	var warnings []string

	statusCategory := classifyStatusCode(res.StatusCode)
	bodySize := len(res.Body)
	contentType := res.Headers.Get("Content-Type")

	if contentType != "" {
		parsedType, _, err := mime.ParseMediaType(contentType)

		if err != nil {
			warnings = append(warnings, "Errore durante il parsing del media type")
		}
		mediaType = parsedType
	} else {
		mediaType = "unavailable"
	}
	isJson := json.Valid(res.Body)

	summary := ResponseSummary{
		StatusCode:     res.StatusCode,
		StatusCategory: statusCategory,
		BodySize:       bodySize,
		ContentType:    mediaType,
		Duration:       res.Duration,
		HeaderCount:    len(res.Headers),
		IsJson:         isJson,
	}

	return summary, nil
}
