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

func (client *Client) Do(req *http.Request) (ServerResponse, error) {
	start := time.Now()

	res, err := client.httpClient.Do(req)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("[-] Errore durante l'invio della richiesta: %w", err)
	}
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("[-] Errore durante la lettura del body: %w", err)
	}

	duration := time.Since(start)
	serverResponse := ServerResponse{
		StatusCode:    res.StatusCode,
		Headers:       res.Header.Clone(),
		Body:          body,
		Duration:      duration,
		ContentLength: res.ContentLength,
	}

	defer res.Body.Close()

	return serverResponse, nil
}

func (client *Client) Get(server string) (ServerResponse, error) {
	start := time.Now()

	response, err := client.httpClient.Get(server)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("HTTP error: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("IO error: %w", err)
	}
	duration := time.Since(start)

	serverResponse := ServerResponse{
		StatusCode:    response.StatusCode,
		Headers:       response.Header,
		Body:          body,
		Duration:      duration,
		ContentLength: response.ContentLength,
	}

	return serverResponse, nil
}
