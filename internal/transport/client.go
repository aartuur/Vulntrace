package transport

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func NewVulntraceHttpClient(timeout time.Duration) *http.Client {
	client := &http.Client{
		Timeout: timeout,
	}

	return client
}

func Get(server string) (ServerResponse, error) {
	client := NewVulntraceHttpClient(10 * time.Second)
	start := time.Now()

	response, err := client.Get(server)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("[-] HTTP error: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return ServerResponse{}, fmt.Errorf("[-] IO error: %w", err)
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
