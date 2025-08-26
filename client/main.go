package main

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/quic-go/quic-go/http3"
)

func main() {
	// Create HTTP/3 transport
	transport := &http3.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // For self-signed certs in dev
		},
	}
	defer transport.Close()

	// Create HTTP client with HTTP/3 transport
	client := &http.Client{
		Transport: transport,
	}

	// Test different methods
	sendRequest(client, "GET", "https://localhost:4433/get", nil)
	sendRequest(client, "POST", "https://localhost:4433/post", []byte("Hello from POST"))
	sendRequest(client, "PUT", "https://localhost:4433/put", nil)
	sendRequest(client, "DELETE", "https://localhost:4433/delete", nil)
}

func sendRequest(client *http.Client, method, url string, body []byte) {
	var reqBody io.Reader
	if body != nil {
		reqBody = bytes.NewBuffer(body)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		log.Fatalf("Failed to create %s request: %v", method, err)
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Fatalf("Failed to send %s request: %v", method, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	fmt.Printf("%s Response: %s\n", method, string(respBody))
}
