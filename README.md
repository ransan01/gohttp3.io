# HTTP/3 Go Implementation Example

A demonstration of HTTP/3 client-server communication using the [quic-go](https://github.com/quic-go/quic-go) library. This project showcases how to build an HTTP/3 server with automatic TLS certificate generation and a corresponding HTTP/3 client in Go.

## Features

- ✨ **HTTP/3 Server** with support for GET, POST, PUT, and DELETE methods
- 🔐 **Automatic TLS Certificate Generation** using OpenSSL
- 🧹 **Graceful Shutdown** with automatic cleanup of generated certificates
- 🚀 **HTTP/3 Client** using QUIC transport
- 🔄 **Unique Certificate Names** using UUID to avoid conflicts

## Prerequisites

- Go 1.20 or higher
- OpenSSL (for certificate generation)
- Windows, Linux, or macOS

## Installation

1. Clone the repository:
```bash
git clone https://github.com/ransan01/gohttp3.io.git
cd gohttp3.io
```

2. Install dependencies:
```bash
go mod download
```

## Project Structure

```
gohttp3.io/
├── server/
│   ├── main.go      # HTTP/3 server implementation
│   └── handlers.go  # HTTP request handlers
├── client/
│   └── main.go      # HTTP/3 client implementation
├── go.mod           # Go module file
└── README.md        # This file
```

## Usage

### Running the Server

The server automatically generates self-signed TLS certificates if they don't exist and cleans them up on shutdown.

```bash
cd server
go run main.go handlers.go
```

The server will:
- Generate unique TLS certificates (e.g., `cert-abc123.pem` and `key-abc123.pem`)
- Listen on `https://localhost:4433`
- Handle HTTP/3 requests for `/get`, `/post`, `/put`, and `/delete` endpoints
- Support graceful shutdown with `Ctrl+C`
- Automatically delete generated certificates on shutdown

### Running the Client

In a separate terminal, run the client to test HTTP/3 communication:

```bash
cd client
go run main.go
```

The client will:
- Connect to the server using HTTP/3 over QUIC
- Send test requests using GET, POST, PUT, and DELETE methods
- Display the server responses

## Code Examples

### Server Implementation

```go
// Main server setup with automatic certificate generation
func main() {
    mux := http.NewServeMux()
    
    // Register handlers
    mux.HandleFunc("/get", getHandler)
    mux.HandleFunc("/post", postHandler)
    mux.HandleFunc("/put", putHandler)
    mux.HandleFunc("/delete", deleteHandler)
    
    // Generate certificates with unique names
    certFile, keyFile, err := generateCertificates()
    if err != nil {
        log.Fatalf("Failed to generate certificates: %v", err)
    }
    
    // Create HTTP/3 server
    server := http3.Server{
        Addr:    ":4433",
        Handler: mux,
    }
    
    // Setup graceful shutdown
    sigChan := make(chan os.Signal, 1)
    signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
    
    // Start server
    go func() {
        server.ListenAndServeTLS(certFile, keyFile)
    }()
    
    // Wait for shutdown signal
    <-sigChan
    server.Shutdown(context.Background())
    cleanupCertificates(certFile, keyFile)
}
```

### Client Implementation

```go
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
    
    // Send test requests
    sendRequest(client, "GET", "https://localhost:4433/get", nil)
    sendRequest(client, "POST", "https://localhost:4433/post", []byte("Hello HTTP/3"))
}
```

### Certificate Generation

The server uses OpenSSL to generate self-signed certificates with unique filenames:

```go
func generateCertificates() (string, string, error) {
    u := shortuuid.New()
    certFile := fmt.Sprintf("cert-%s.pem", u)
    keyFile := fmt.Sprintf("key-%s.pem", u)
    
    cmd := exec.Command("openssl",
        "req", "-x509",
        "-newkey", "rsa:2048",
        "-nodes",
        "-keyout", keyFile,
        "-out", certFile,
        "-days", "365",
        "-subj", "/CN=localhost",
    )
    
    if err := cmd.Run(); err != nil {
        return "", "", err
    }
    
    return certFile, keyFile, nil
}
```

## API Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| GET    | `/get`   | Returns a simple GET response |
| POST   | `/post`  | Accepts and echoes POST body |
| PUT    | `/put`   | Returns a simple PUT response |
| DELETE | `/delete`| Returns a simple DELETE response |

## Example Output

### Server Output
```
Generating self-signed certificates...
Certificates generated successfully
HTTP/3 server listening on https://localhost:4433

^C
Received interrupt signal, shutting down gracefully...
Cleaning up generated certificates...
Deleted cert-abc123.pem
Deleted key-abc123.pem
Certificate cleanup completed
```

### Client Output
```
GET Response: Received GET request
POST Response: Received POST with body: Hello HTTP/3
PUT Response: Received PUT request
DELETE Response: Received DELETE request
```

## Features in Detail

### HTTP/3 Protocol
- Uses QUIC as the transport protocol
- Provides improved performance over HTTP/2
- Reduces connection establishment time
- Better handles packet loss

### Graceful Shutdown
- Listens for interrupt signals (Ctrl+C)
- Properly closes active connections
- Cleans up generated resources

### Security
- Automatic TLS certificate generation
- Support for custom TLS configurations
- Secure by default with HTTPS

## Dependencies

- [quic-go](https://github.com/quic-go/quic-go) - QUIC and HTTP/3 implementation in Go
- [shortuuid](https://github.com/lithammer/shortuuid) - Short UUID generation for unique filenames

## Building

### Build Server
```bash
cd server
go build -o server.exe main.go handlers.go  # Windows
go build -o server main.go handlers.go       # Linux/macOS
```

### Build Client
```bash
cd client
go build -o client.exe main.go  # Windows
go build -o client main.go       # Linux/macOS
```

## Troubleshooting

### Certificate Issues
- Ensure OpenSSL is installed and available in PATH
- Check file permissions for certificate generation
- Verify no conflicting certificates exist

### Connection Issues
- Ensure the server is running before starting the client
- Check firewall settings for port 4433
- Verify no other service is using port 4433

### Build Issues
- Ensure Go version 1.20 or higher is installed
- Run `go mod tidy` to resolve dependency issues
- Check for any conflicting module versions

## Contributing

Feel free to submit issues and enhancement requests!

## License

This project is provided as an example for educational purposes.

## Acknowledgments

- The [quic-go](https://github.com/quic-go/quic-go) team for the excellent HTTP/3 implementation
- The Go community for continuous support and improvements

## Further Reading

- [HTTP/3 RFC 9114](https://www.rfc-editor.org/rfc/rfc9114.html)
- [QUIC RFC 9000](https://www.rfc-editor.org/rfc/rfc9000.html)
- [quic-go Documentation](https://github.com/quic-go/quic-go/wiki)
- [HTTP/3 Explained](https://http3-explained.haxx.se/)
