package transport

import (
	"context"
	"errors"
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

func (client *Client) Do(context context.Context, req *Request) (ServerResponse, error) {
	if req == nil {
		return ServerResponse{}, errors.New("request cannot be nil")
	}
	start := time.Now()

	request, err := req.Build(context)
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

func (client *Client) Get(context context.Context, request *Request) (ServerResponse, error) {
	if request == nil {
		return ServerResponse{}, errors.New("request cannot be nil")
	}
	localReq := *request
	localReq.Method = http.MethodGet

	return client.Do(context, &localReq)
}
