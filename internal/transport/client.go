package transport

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type VulntraceHttpClient struct {
	httpClient *http.Client
}

func NewVulntraceHttpClient(timeout time.Duration) *VulntraceHttpClient {
	return &VulntraceHttpClient{
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}

func Get(client *VulntraceHttpClient, server string) (ServerResponse, error) {
	start := time.Now()

	response, err := client.httpClient.Get(server)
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
