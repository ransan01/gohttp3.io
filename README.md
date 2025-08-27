# HTTP/3 Go Implementation Example

A comprehensive demonstration of HTTP/3, HTTP/2, and HTTP/1.1 server with automatic protocol negotiation using the [quic-go](https://github.com/quic-go/quic-go) library. This project showcases how to build a multi-protocol HTTP server with automatic TLS certificate generation and a corresponding HTTP/3 client in Go.

## Features

- ✨ **Multi-Protocol Server** supporting HTTP/3, HTTP/2, and HTTP/1.1 simultaneously
- 🔐 **Automatic TLS Certificate Generation** using OpenSSL with proper SAN extensions
- 🧹 **Graceful Shutdown** with automatic cleanup of generated certificates
- 🚀 **HTTP/3 Client** using QUIC transport for testing
- 🔄 **Unique Certificate Names** using UUID to avoid conflicts
- 📡 **Protocol Detection** - Server shows which protocol was used for each request
- 🌐 **Alt-Svc Headers** for HTTP/3 advertisement to compatible clients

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
├── http3server/
│   ├── main.go      # Multi-protocol HTTP server implementation
│   └── handlers.go  # HTTP request handlers with protocol detection
├── http3client/
│   └── main.go      # HTTP/3 client implementation
├── common.go        # Shared constants (PORT configuration)
├── go.mod           # Go module file
├── go.sum           # Dependency lock file
└── README.md        # This file
```

## Configuration

The server runs on port **8443** by default (configured in `common.go`).

## Usage

### Running the Server

The server automatically generates self-signed TLS certificates with proper Subject Alternative Names (SAN) for localhost and 127.0.0.1.

```bash
cd http3server
go run main.go handlers.go
```

The server will:
- Generate unique TLS certificates (e.g., `cert-abc123.pem` and `key-abc123.pem`)
- Listen on `https://localhost:8443`
- Support HTTP/3, HTTP/2, and HTTP/1.1 simultaneously
- Handle `/get`, `/post`, `/put`, and `/delete` endpoints
- Show which protocol was used for each request
- Support graceful shutdown with `Ctrl+C`
- Automatically delete generated certificates on shutdown

### Running the HTTP/3 Client

In a separate terminal, run the client to test HTTP/3 communication:

```bash
cd http3client
go run main.go
```

The client will:
- Connect to the server using HTTP/3 over QUIC
- Send test requests using GET, POST, PUT, and DELETE methods
- Display the server responses

## Testing with Different Tools

### Testing HTTP/3 (Recommended - Use the provided client)
```bash
cd http3client
go run main.go
```

### Testing with curl (HTTP/2 or HTTP/1.1 fallback)
```bash
# Using curl.exe on Windows (if available)
curl.exe https://localhost:8443/get --insecure

# The server will use HTTP/2 or HTTP/1.1 (not HTTP/3)
```

### Testing with PowerShell (HTTP/1.1)
```powershell
# PowerShell 7+
Invoke-WebRequest -Uri "https://localhost:8443/get" -SkipCertificateCheck

# Older PowerShell versions
[System.Net.ServicePointManager]::ServerCertificateValidationCallback = {$true}
Invoke-WebRequest -Uri "https://localhost:8443/get"
```

### Testing with a Web Browser
Simply navigate to `https://localhost:8443/get` in your browser. Most modern browsers will use HTTP/2 (not HTTP/3 unless specifically configured).

## Code Examples

### Multi-Protocol Server Setup

```go
// The server supports all three protocols with a single function call!
func main() {
    mux := http.NewServeMux()
    
    // Register handlers
    mux.HandleFunc("/get", getHandler)
    mux.HandleFunc("/post", postHandler)
    mux.HandleFunc("/put", putHandler)
    mux.HandleFunc("/delete", deleteHandler)
    
    // Generate certificates with proper SAN
    certFile, keyFile, err := generateCertificates()
    if err != nil {
        log.Fatalf("Failed to generate certificates: %v", err)
    }
    
    // This single function handles HTTP/3, HTTP/2, and HTTP/1.1!
    err = http3.ListenAndServeTLS(":8443", certFile, keyFile, mux)
}
```

### HTTP/3 Client Implementation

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
    sendRequest(client, "GET", "https://localhost:8443/get", nil)
    sendRequest(client, "POST", "https://localhost:8443/post", []byte("Hello HTTP/3"))
}
```

### Certificate Generation with SAN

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
        "-addext", "subjectAltName=DNS:localhost,IP:127.0.0.1",
    )
    
    return certFile, keyFile, cmd.Run()
}
```

### Protocol Detection in Handlers

```go
func getHandler(w http.ResponseWriter, r *http.Request) {
    // Advertise HTTP/3 support
    w.Header().Set("Alt-Svc", fmt.Sprintf(`h3=":%d"; ma=86400`, PORT))
    
    // Show which protocol was used
    w.Header().Set("X-Protocol-Used", r.Proto)
    
    fmt.Printf("GET request received via %s from %s\n", r.Proto, r.RemoteAddr)
    fmt.Fprintf(w, "Received GET request via %s\n", r.Proto)
}
```

## API Endpoints

| Method | Endpoint  | Description |
|--------|-----------|-------------|
| GET    | `/get`    | Returns request details and protocol used |
| POST   | `/post`   | Accepts and echoes POST body with protocol info |
| PUT    | `/put`    | Returns PUT confirmation with protocol info |
| DELETE | `/delete` | Returns DELETE confirmation with protocol info |

## Example Output

### Server Output
```
Generating self-signed certificates...
Certificates generated successfully
Starting server with HTTP/1.1, HTTP/2, and HTTP/3 support on port 8443
Visit: https://localhost:8443/get
GET request received via HTTP/3.0 from [::1]:54321
POST request received via HTTP/3.0 from [::1]:54322
PUT request received via HTTP/3.0 from [::1]:54323
DELETE request received via HTTP/3.0 from [::1]:54324

^C
Received interrupt signal, shutting down...
Cleaning up generated certificates...
Certificate cleanup completed
```

### Client Output
```
GET Response: Received GET request via HTTP/3.0
POST Response: Received POST via HTTP/3.0 with body: Hello from POST
PUT Response: Received PUT request via HTTP/3.0
DELETE Response: Received DELETE request via HTTP/3.0
```

## Protocol Support Details

### HTTP/3
- Uses QUIC as the transport protocol
- Provides improved performance and reduced latency
- Better handles packet loss and connection migration
- Requires specialized clients (like the provided http3client)

### HTTP/2
- Multiplexed streams over a single TCP connection
- Server push capability (though not implemented in this example)
- Binary protocol with header compression
- Supported by most modern browsers and tools

### HTTP/1.1
- Traditional HTTP protocol
- Universal compatibility
- Fallback for older clients

## Building Executables

### Build Server
```bash
cd http3server
go build -o http3server.exe .  # Windows
go build -o http3server .       # Linux/macOS
```

### Build Client
```bash
cd http3client
go build -o http3client.exe .  # Windows
go build -o http3client .       # Linux/macOS
```

## Troubleshooting

### Port 8443 Already in Use
```bash
# Windows - Find process using port 8443
netstat -ano | findstr :8443

# Linux/macOS
lsof -i :8443
```

### Certificate Issues
- Ensure OpenSSL is installed and in PATH
- Check write permissions in the current directory
- Verify no antivirus is blocking certificate generation

### Connection Refused
- Ensure the server is running before starting the client
- Check firewall settings for port 8443
- Verify the server started successfully without errors

### Protocol Version Issues
- Standard curl doesn't support HTTP/3 - use the provided client
- Browsers typically use HTTP/2, not HTTP/3 by default
- Check server logs to see which protocol is being used

## Dependencies

- [quic-go](https://github.com/quic-go/quic-go) - QUIC and HTTP/3 implementation in Go
- [shortuuid](https://github.com/lithammer/shortuuid) - Short UUID generation for unique filenames

## Performance Tips

1. **HTTP/3 Benefits**: Best for high-latency or unreliable networks
2. **HTTP/2 Benefits**: Good for multiplexing many requests
3. **Connection Reuse**: The client can be modified to reuse connections for better performance

## Security Notes

- The example uses self-signed certificates (development only)
- For production, use proper certificates from a CA
- The `InsecureSkipVerify` flag should never be used in production
- Consider implementing rate limiting and authentication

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
- [HTTP/2 RFC 7540](https://www.rfc-editor.org/rfc/rfc7540.html)
- [quic-go Documentation](https://github.com/quic-go/quic-go/wiki)
- [HTTP/3 Explained](https://http3-explained.haxx.se/)
- [Alt-Svc Header Specification](https://www.rfc-editor.org/rfc/rfc7838.html)