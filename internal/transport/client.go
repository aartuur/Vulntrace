package transport

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type Client struct {
	httpClient *http.Client
}

func NewClient(timeout time.Duration) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func (client *Client) Do(req *Request) (ServerResponse, error) {
	start := time.Now()

	request, err := req.Build()
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante la costruzione della richiesta: %w", err)
	}
	res, err := client.httpClient.Do(request)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante l'invio della richiesta: %w", err)
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante la lettura del body: %w", err)
	}

	duration := time.Since(start)
	serverResponse := ServerResponse{
		StatusCode:    res.StatusCode,
		Headers:       res.Header.Clone(),
		Body:          body,
		Duration:      duration,
		ContentLength: res.ContentLength,
	}

	return serverResponse, nil
}

func (client *Client) Get(request *Request) (ServerResponse, error) {
	request.Method = http.MethodGet
	res, err := client.Do(request)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante l'invio della richiesta: %w", err)
	}

	serverResponse := ServerResponse{
		StatusCode:    res.StatusCode,
		Headers:       res.Headers,
		Body:          res.Body,
		Duration:      res.Duration,
		ContentLength: res.ContentLength,
	}

	return serverResponse, nil
}
