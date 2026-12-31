package analysis

import (
	"time"
)

type ResponseSummary struct {
	StatusCode     int
	StatusCategory string
	BodySize       int
	ContentType    string
	Duration       time.Duration
	HeaderCount    int
	IsJson         bool
	Warnings       []string
}

func ClassifyStatusCode(statusCode int) string {
	switch statusCode / 100 {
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
