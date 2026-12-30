package transport

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

func SimpleGetRequest(server string) ServerResponse {
	response, err := http.Get(server)
	start := time.Now()
	body, err := io.ReadAll(response.Body)

	if err != nil {
		fmt.Fprintf(os.Stderr, "[-] Connection error %s ", err.Error())
	}

	defer response.Body.Close()
	duration := time.Since(start)

	serverResponse := ServerResponse{
		StatusCode:    response.StatusCode,
		Headers:       response.Header,
		Body:          body,
		Duration:      duration,
		ContentLength: response.ContentLength,
	}

	return serverResponse
}
