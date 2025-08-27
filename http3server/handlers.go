package main

import (
	"fmt"
	"io"
	"net/http"

	gohttp3 "github.com/ransan01/gohttp3.io"
)

func getHandler(w http.ResponseWriter, r *http.Request) {
	// Advertise HTTP/3 support
	w.Header().Set("Alt-Svc", fmt.Sprintf(`h3=":%d"; ma=86400`, gohttp3.PORT))

	// Also add some debugging headers
	w.Header().Set("X-Protocol-Used", r.Proto)
	w.Header().Set("Cache-Control", "no-cache")

	// Log the protocol used
	fmt.Printf("GET request received via %s from %s\n", r.Proto, r.RemoteAddr)

	response := fmt.Sprintf("Received GET request via %s\nTime: %s\nHeaders: %v\n",
		r.Proto,
		fmt.Sprintf("%d", len(r.Header)),
		r.Header.Get("User-Agent"))

	fmt.Fprintf(w, "%s", response)
}

func postHandler(w http.ResponseWriter, r *http.Request) {
	// Advertise HTTP/3 support
	w.Header().Set("Alt-Svc", fmt.Sprintf(`h3=":%d"; ma=86400`, gohttp3.PORT))

	// Also add some debugging headers
	w.Header().Set("X-Protocol-Used", r.Proto)
	w.Header().Set("Cache-Control", "no-cache")

	body, _ := io.ReadAll(r.Body)
	defer r.Body.Close()

	fmt.Printf("POST request received via %s from %s\n", r.Proto, r.RemoteAddr)

	fmt.Fprintf(w, "Received POST via %s with body: %s\n", r.Proto, string(body))
}

func putHandler(w http.ResponseWriter, r *http.Request) {
	// Advertise HTTP/3 support
	w.Header().Set("Alt-Svc", fmt.Sprintf(`h3=":%d"; ma=86400`, gohttp3.PORT))

	// Also add some debugging headers
	w.Header().Set("X-Protocol-Used", r.Proto)
	w.Header().Set("Cache-Control", "no-cache")

	fmt.Printf("PUT request received via %s from %s\n", r.Proto, r.RemoteAddr)

	fmt.Fprintf(w, "Received PUT request via %s\n", r.Proto)
}

func deleteHandler(w http.ResponseWriter, r *http.Request) {
	// Advertise HTTP/3 support
	w.Header().Set("Alt-Svc", fmt.Sprintf(`h3=":%d"; ma=86400`, gohttp3.PORT))

	// Also add some debugging headers
	w.Header().Set("X-Protocol-Used", r.Proto)
	w.Header().Set("Cache-Control", "no-cache")

	fmt.Printf("DELETE request received via %s from %s\n", r.Proto, r.RemoteAddr)

	fmt.Fprintf(w, "Received DELETE request via %s\n", r.Proto)
}
