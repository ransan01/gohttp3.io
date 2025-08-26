package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"syscall"

	"github.com/lithammer/shortuuid/v4"
	"github.com/quic-go/quic-go/http3"
)

func main() {
	mux := http.NewServeMux()

	// Handle GET
	mux.HandleFunc("/get", getHandler)

	// Handle POST
	mux.HandleFunc("/post", postHandler)

	// Handle PUT
	mux.HandleFunc("/put", putHandler)

	// Handle DELETE
	mux.HandleFunc("/delete", deleteHandler)

	// Generate self-signed certificates if they don't exist
	certFile, keyFile, err := generateCertificates()
	if err != nil {
		log.Fatalf("Failed to generate certificates: %v", err)
	}

	server := http3.Server{
		Addr:    ":4433",
		Handler: mux,
	}

	// Create a channel to listen for interrupt signals
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	// Start server in a goroutine
	serverErr := make(chan error, 1)
	go func() {
		fmt.Println("HTTP/3 server listening on https://localhost:4433")
		serverErr <- server.ListenAndServeTLS(certFile, keyFile)
	}()

	// Wait for interrupt signal or server error
	select {
	case <-sigChan:
		fmt.Println("\nReceived interrupt signal, shutting down gracefully...")
		server.Shutdown(context.Background())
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

	// Build the OpenSSL command
	cmd := exec.Command("openssl",
		"req",
		"-x509",
		"-newkey", "rsa:2048",
		"-nodes",
		"-keyout", keyFile,
		"-out", certFile,
		"-days", "1",
		"-subj", "/CN=localhost",
	)

	// Capture output for debugging
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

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

	// Delete cert.pem
	if err := os.Remove(certFile); err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Warning: Failed to delete %s: %v", certFile, err)
		}
	} else {
		fmt.Printf("Deleted %s\n", certFile)
	}

	// Delete key.pem
	if err := os.Remove(keyFile); err != nil {
		if !os.IsNotExist(err) {
			log.Printf("Warning: Failed to delete %s: %v", keyFile, err)
		}
	} else {
		fmt.Printf("Deleted %s\n", keyFile)
	}

	fmt.Println("Certificate cleanup completed")
}
