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
	httpClient  *http.Client
	MaxBodySize int64
}

var ErrBodyTooLarge = errors.New("response body exceeds maximum size")

func NewClient(timeout time.Duration, maxBodySize int64) *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: timeout,
		},
		MaxBodySize: maxBodySize,
	}
}

func (client *Client) Do(ctx context.Context, req *Request) (ServerResponse, error) {
	if req == nil {
		return ServerResponse{}, errors.New("request cannot be nil")
	}
	start := time.Now()

	request, err := req.Build(ctx)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante la costruzione della richiesta: %w", err)
	}
	res, err := client.httpClient.Do(request)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Errore durante l'invio della richiesta: %w", err)
	}
	defer res.Body.Close()

	limit := io.LimitReader(res.Body, client.MaxBodySize+1)

	body, err := io.ReadAll(limit)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("Read error: %w", err)
	}

	if int64(len(body)) > client.MaxBodySize {
		return ServerResponse{}, ErrBodyTooLarge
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

func (client *Client) Get(ctx context.Context, request *Request) (ServerResponse, error) {
	if request == nil {
		return ServerResponse{}, errors.New("request cannot be nil")
	}
	localReq := *request
	localReq.Method = http.MethodGet

	return client.Do(ctx, &localReq)
}
