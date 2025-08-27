package main

import (
	"bytes"
	"crypto/tls"
	"fmt"
	"io"
	"log"
	"net/http"

	"github.com/quic-go/quic-go/http3"
	gohttp3 "github.com/ransan01/gohttp3.io"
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
	sendRequest(client, "GET", fmt.Sprintf("https://localhost:%d/get", gohttp3.PORT), nil)
	sendRequest(client, "POST", fmt.Sprintf("https://localhost:%d/post", gohttp3.PORT), []byte("Hello from POST"))
	sendRequest(client, "PUT", fmt.Sprintf("https://localhost:%d/put", gohttp3.PORT), nil)
	sendRequest(client, "DELETE", fmt.Sprintf("https://localhost:%d/delete", gohttp3.PORT), nil)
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
