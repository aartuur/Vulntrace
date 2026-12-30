package transport

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func SimpleGetRequest(server string) (ServerResponse, error) {
	start := time.Now()
	response, httpError := http.Get(server)

	if httpError != nil {
		return ServerResponse{}, fmt.Errorf("[-] Problem while trying to contact HTTP server ...")
	}
	defer response.Body.Close() // va messo sempre dopo aver verificato che la richiesta sia andata a buon fine così da rilasciare subito le risorse in caso di fallimenti futuri

	body, readingError := io.ReadAll(response.Body)
	if readingError != nil {
		return ServerResponse{}, fmt.Errorf("[-] Problem while reading HTTP response...")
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
