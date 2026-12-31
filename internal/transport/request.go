package transport

import (
	"context"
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

func (r *Request) Build(context context.Context) (*http.Request, error) {
	req, err := http.NewRequestWithContext(
		context,
		r.Method,
		r.URL,
		r.Body,
	)
	if err != nil {
		return nil, fmt.Errorf("Errore durante la creazione della richiesta: %w", err) // restituibile nil qui perchè è un puntatore
	}

	if r.Headers != nil {
		req.Header = r.Headers.Clone()
	}

	return req, nil
}
