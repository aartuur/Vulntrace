package transport

import (
	"fmt"
	"io"
	"net/http"
)

type Request struct {
	Method  string
	URL     string
	Headers http.Header
	Body    io.Reader
}

func (r *Request) Build() (*http.Request, error) {
	req, err := http.NewRequest(
		r.Method,
		r.URL,
		r.Body,
	)
	if err != nil {
		return &http.Request{}, fmt.Errorf("Errore durante la creazione della richiesta: %v", err)
	}

	req.Header = r.Headers.Clone()

	return req, nil
}
