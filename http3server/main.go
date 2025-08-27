package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/lithammer/shortuuid/v4"
	"github.com/quic-go/quic-go/http3"
	gohttp3 "github.com/ransan01/gohttp3.io"
)

func main() {
	mux := http.NewServeMux()

	// Handle routes
	mux.HandleFunc("/get", getHandler)
	mux.HandleFunc("/post", postHandler)
	mux.HandleFunc("/put", putHandler)
	mux.HandleFunc("/delete", deleteHandler)

	// Generate self-signed certificates if they don't exist
	certFile, keyFile, err := generateCertificates()
	if err != nil {
		log.Fatalf("Failed to generate certificates: %v", err)
	}

	// Create a channel to listen for interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		fmt.Printf("Starting server with HTTP/1.1, HTTP/2, and HTTP/3 support on port %d\n", gohttp3.PORT)
		fmt.Printf("Visit: https://localhost:%d/get\n", gohttp3.PORT)

		// This single function call handles all three protocols!
		err := http3.ListenAndServeTLS(fmt.Sprintf(":%d", gohttp3.PORT), certFile, keyFile, mux)
		if err != nil {
			serverErr <- err
		}
	}()

	// Wait for interrupt signal or server error
	select {
	case <-sigChan:
		fmt.Println("\nReceived interrupt signal, shutting down...")
	case err := <-serverErr:
		if err != nil {
			log.Printf("Server error: %v", err)
		}
	}

	// Cleanup certificates if we generated them
	cleanupCertificates(certFile, keyFile)
}

// generateCertificates creates self-signed certificates using OpenSSL
func generateCertificates() (string, string, error) {
	fmt.Println("Generating self-signed certificates...")

	u := shortuuid.New()
	certFile := fmt.Sprintf("cert-%s.pem", u)
	keyFile := fmt.Sprintf("key-%s.pem", u)

	// Build the OpenSSL command with proper SAN extension
	cmd := exec.Command("openssl",
		"req",
		"-x509",
		"-newkey", "rsa:2048",
		"-nodes",
		"-keyout", keyFile,
		"-out", certFile,
		"-days", "365",
		"-subj", "/CN=localhost",
		"-addext", "subjectAltName=DNS:localhost,IP:127.0.0.1",
	)

	// Capture output for debugging
	//cmd.Stdout = os.Stdout
	//cmd.Stderr = os.Stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		return "", "", fmt.Errorf("failed to run openssl command: %w", err)
	}

	fmt.Println("Certificates generated successfully")
	return certFile, keyFile, nil
}

// cleanupCertificates removes generated certificate files
func cleanupCertificates(certFile, keyFile string) {
	fmt.Println("Cleaning up generated certificates...")

	os.Remove(certFile)
	os.Remove(keyFile)

	fmt.Println("Certificate cleanup completed")
}
