package transport

import (
	"net/http"
	"time"
)

type ServerResponse struct {
	StatusCode    int
	Headers       http.Header
	Body          []byte
	Duration      time.Duration
	ContentLength int64
}
