package analysis

import (
	"time"

	"github.com/aartuur/Vulntrace/internal/transport"
)

type ResponseSummary struct {
	StatusCode     int
	StatusCategory string
	BodySize       int
	ContentType    string
	Duration       time.Duration
	HeaderCount    int
	isJson         bool
}

func classifyStatusCode(response transport.ServerResponse) string {
	switch response.StatusCode / 100 {
	case 1:
		return "informational"
	case 2:
		return "success"
	case 3:
		return "redirection"
	case 4:
		return "client-error"
	case 5:
		return "server-error"
	default:
		return "not-valid"
	}
}
